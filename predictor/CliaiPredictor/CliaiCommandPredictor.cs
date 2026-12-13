using System.Collections.Concurrent;
using System.Diagnostics;
using System.Management.Automation;
using System.Management.Automation.Runspaces;
using System.Management.Automation.Subsystem;
using System.Management.Automation.Subsystem.Prediction;
using System.Text;
using System.Text.Json;

namespace CliaiPredictor;

public sealed class CliaiCommandPredictor : ICommandPredictor
{
    private static readonly Guid PredictorId = new("5f593508-3fd9-4af3-a9d9-b0a76be8d259");
    private static readonly PredictorBridgeClient Bridge = new();
    private readonly object _cacheSync = new();
    private string? _lastInput;
    private string? _lastCwd;
    private IReadOnlyList<string> _lastSuggestions = Array.Empty<string>();
    private string? _lastAcceptedInput;
    private string? _lastAcceptedCwd;
    private string? _lastAcceptedSuggestion;

    public Guid Id => PredictorId;

    public string Name => "CliaiPredictor";

    public string Description => "Real-time command prediction powered by cliai.";

    public SuggestionPackage GetSuggestion(
        PredictionClient client,
        PredictionContext context,
        CancellationToken cancellationToken)
    {
        var input = context?.InputAst?.Extent?.Text ?? string.Empty;
        input = input.Trim();
        if (string.IsNullOrWhiteSpace(input))
        {
            return default;
        }

        var cwd = ResolveCurrentDirectory();
        if (TryGetCachedSuggestion(input, cwd, out var cachedSuggestions))
        {
            return BuildSuggestionPackage(cachedSuggestions);
        }

        var suggestions = Bridge.Query(input, cwd, 8, cancellationToken);
        if (suggestions.Count == 0)
        {
            return default;
        }

        lock (_cacheSync)
        {
            _lastInput = input;
            _lastCwd = cwd;
            _lastSuggestions = suggestions;
        }

        return BuildSuggestionPackage(suggestions);
    }

    public bool CanAcceptFeedback(PredictionClient client, PredictorFeedbackKind feedback) =>
        feedback == PredictorFeedbackKind.SuggestionAccepted;

    public void OnSuggestionDisplayed(PredictionClient client, uint session, int countOrIndex)
    {
    }

    public void OnSuggestionAccepted(PredictionClient client, uint session, string acceptedSuggestion)
    {
        if (string.IsNullOrWhiteSpace(acceptedSuggestion))
        {
            return;
        }

        lock (_cacheSync)
        {
            _lastAcceptedSuggestion = acceptedSuggestion;
            if (!string.IsNullOrWhiteSpace(_lastInput))
            {
                _lastAcceptedInput = _lastInput;
                _lastAcceptedCwd = _lastCwd;
            }
        }
    }

    public void OnCommandLineAccepted(PredictionClient client, IReadOnlyList<string> history)
    {
    }

    public void OnCommandLineExecuted(PredictionClient client, string commandLine, bool success)
    {
    }

    private static SuggestionPackage BuildSuggestionPackage(IReadOnlyList<string> suggestions)
    {
        var items = new List<PredictiveSuggestion>(suggestions.Count);
        foreach (var suggestion in suggestions)
        {
            if (!string.IsNullOrWhiteSpace(suggestion) && !suggestion.Contains('\n') && !suggestion.Contains('\r'))
            {
                items.Add(new PredictiveSuggestion(suggestion));
            }
        }

        return items.Count == 0 ? default : new SuggestionPackage(items);
    }

    private bool TryGetCachedSuggestion(string input, string cwd, out IReadOnlyList<string> suggestions)
    {
        lock (_cacheSync)
        {
            if (!string.IsNullOrWhiteSpace(_lastAcceptedInput) &&
                !string.IsNullOrWhiteSpace(_lastAcceptedSuggestion) &&
                string.Equals(_lastAcceptedCwd, cwd, StringComparison.OrdinalIgnoreCase) &&
                input.StartsWith(_lastAcceptedInput, StringComparison.OrdinalIgnoreCase) &&
                _lastAcceptedSuggestion.StartsWith(input, StringComparison.OrdinalIgnoreCase))
            {
                var matched = new List<string> { _lastAcceptedSuggestion };
                foreach (var candidate in _lastSuggestions)
                {
                    if (!string.Equals(candidate, _lastAcceptedSuggestion, StringComparison.OrdinalIgnoreCase) &&
                        candidate.StartsWith(input, StringComparison.OrdinalIgnoreCase))
                    {
                        matched.Add(candidate);
                    }
                }

                suggestions = matched;
                return true;
            }

            if (!string.IsNullOrWhiteSpace(_lastInput) &&
                _lastSuggestions.Count > 0 &&
                string.Equals(_lastCwd, cwd, StringComparison.OrdinalIgnoreCase) &&
                string.Equals(_lastInput, input, StringComparison.OrdinalIgnoreCase))
            {
                suggestions = _lastSuggestions;
                return true;
            }
        }

        suggestions = Array.Empty<string>();
        return false;
    }

    private static string ResolveCurrentDirectory()
    {
        try
        {
            var runspace = Runspace.DefaultRunspace;
            var path = runspace?.SessionStateProxy?.Path?.CurrentFileSystemLocation?.ProviderPath;
            if (!string.IsNullOrWhiteSpace(path))
            {
                return path;
            }
        }
        catch
        {
        }

        return Environment.CurrentDirectory;
    }

    internal static void WarmUp() => Bridge.EnsureStarted();

    internal static void Shutdown() => Bridge.Dispose();
}

public sealed class Init : IModuleAssemblyInitializer, IModuleAssemblyCleanup
{
    public void OnImport()
    {
        CliaiCommandPredictor.WarmUp();
        SubsystemManager.RegisterSubsystem(SubsystemKind.CommandPredictor, new CliaiCommandPredictor());
    }

    public void OnRemove(PSModuleInfo psModuleInfo)
    {
        SubsystemManager.UnregisterSubsystem(SubsystemKind.CommandPredictor, new Guid("5f593508-3fd9-4af3-a9d9-b0a76be8d259"));
        CliaiCommandPredictor.Shutdown();
    }
}

internal sealed class PredictorBridgeClient : IDisposable
{
    private static readonly TimeSpan ColdStartReadTimeout = TimeSpan.FromMilliseconds(250);
    private static readonly TimeSpan WarmReadTimeout = TimeSpan.FromMilliseconds(40);
    private static readonly TimeSpan ColdStartWindow = TimeSpan.FromSeconds(2);

    private readonly object _sync = new();
    private readonly JsonSerializerOptions _jsonOptions = new()
    {
        PropertyNameCaseInsensitive = true
    };
    private readonly ConcurrentDictionary<long, TaskCompletionSource<PredictorBridgeResponse?>> _pending = new();

    private Process? _process;
    private StreamWriter? _stdin;
    private DateTime _startedAtUtc = DateTime.MinValue;
    private long _nextRequestId;
    private int _consecutiveTimeouts;

    public PredictorBridgeClient()
    {
        AppDomain.CurrentDomain.ProcessExit += (_, _) => Dispose();
    }

    public void EnsureStarted()
    {
        lock (_sync)
        {
            EnsureStartedLocked();
        }
    }

    public IReadOnlyList<string> Query(string input, string cwd, int limit, CancellationToken cancellationToken)
    {
        if (cancellationToken.IsCancellationRequested)
        {
            return Array.Empty<string>();
        }

        long requestId;
        TimeSpan timeout;
        var tcs = new TaskCompletionSource<PredictorBridgeResponse?>(TaskCreationOptions.RunContinuationsAsynchronously);

        lock (_sync)
        {
            EnsureStartedLocked();
            if (_stdin is null)
            {
                return Array.Empty<string>();
            }

            requestId = Interlocked.Increment(ref _nextRequestId);
            timeout = CurrentReadTimeout();
            _pending[requestId] = tcs;

            var request = JsonSerializer.Serialize(new PredictorBridgeRequest
            {
                Id = requestId,
                Input = input,
                Cwd = cwd,
                Limit = limit
            });

            try
            {
                _stdin.WriteLine(request);
                _stdin.Flush();
            }
            catch
            {
                _pending.TryRemove(requestId, out _);
                RestartLocked();
                return Array.Empty<string>();
            }
        }

        try
        {
            var completed = tcs.Task.Wait(timeout, cancellationToken);
            if (!completed)
            {
                _pending.TryRemove(requestId, out _);
                var timeouts = Interlocked.Increment(ref _consecutiveTimeouts);
                if (timeouts >= 3)
                {
                    lock (_sync)
                    {
                        RestartLocked();
                    }
                }
                return Array.Empty<string>();
            }

            Interlocked.Exchange(ref _consecutiveTimeouts, 0);
            var response = tcs.Task.Result;
            if (response?.Suggestions is null || !string.IsNullOrWhiteSpace(response.Error))
            {
                return Array.Empty<string>();
            }

            return response.Suggestions
                .Select(item => item.Command)
                .Where(item => !string.IsNullOrWhiteSpace(item))
                .Distinct(StringComparer.OrdinalIgnoreCase)
                .Take(limit)
                .ToArray();
        }
        catch (OperationCanceledException)
        {
            _pending.TryRemove(requestId, out _);
            return Array.Empty<string>();
        }
        catch
        {
            _pending.TryRemove(requestId, out _);
            lock (_sync)
            {
                RestartLocked();
            }
            return Array.Empty<string>();
        }
    }

    public void Dispose()
    {
        lock (_sync)
        {
            DisposeProcessLocked();
        }
    }

    private void EnsureStartedLocked()
    {
        if (_process is { HasExited: false } && _stdin is not null)
        {
            return;
        }

        DisposeProcessLocked();

        var process = new Process
        {
            StartInfo = new ProcessStartInfo
            {
                FileName = ResolveExecutable(),
                Arguments = "predictor serve --limit 8 --shell powershell",
                UseShellExecute = false,
                RedirectStandardInput = true,
                RedirectStandardOutput = true,
                RedirectStandardError = true,
                CreateNoWindow = true,
                StandardInputEncoding = Encoding.UTF8,
                StandardOutputEncoding = Encoding.UTF8,
                StandardErrorEncoding = Encoding.UTF8
            }
        };

        process.ErrorDataReceived += (_, _) => { };
        process.Start();
        process.BeginErrorReadLine();

        _process = process;
        _stdin = process.StandardInput;
        _startedAtUtc = DateTime.UtcNow;
        Interlocked.Exchange(ref _consecutiveTimeouts, 0);

        var stdout = process.StandardOutput;
        _ = Task.Run(() => ReadStdoutLoop(process, stdout));
    }

    private void ReadStdoutLoop(Process process, StreamReader stdout)
    {
        try
        {
            while (true)
            {
                var line = stdout.ReadLine();
                if (line is null)
                {
                    break;
                }

                if (string.IsNullOrWhiteSpace(line))
                {
                    continue;
                }

                PredictorBridgeResponse? response = null;
                try
                {
                    response = JsonSerializer.Deserialize<PredictorBridgeResponse>(line, _jsonOptions);
                }
                catch
                {
                    continue;
                }

                if (response is null)
                {
                    continue;
                }

                if (response.Id > 0 && _pending.TryRemove(response.Id, out var pendingTcs))
                {
                    pendingTcs.TrySetResult(response);
                }
            }
        }
        catch
        {
        }
        finally
        {
            if (ReferenceEquals(_process, process))
            {
                FailPendingRequests();
            }
        }
    }

    private void FailPendingRequests()
    {
        foreach (var pair in _pending)
        {
            if (_pending.TryRemove(pair.Key, out var tcs))
            {
                tcs.TrySetResult(null);
            }
        }
    }

    private void RestartLocked()
    {
        DisposeProcessLocked();
    }

    private void DisposeProcessLocked()
    {
        FailPendingRequests();

        try
        {
            _stdin?.Dispose();
        }
        catch
        {
        }

        if (_process is not null)
        {
            try
            {
                if (!_process.HasExited)
                {
                    _process.Kill(true);
                }
            }
            catch
            {
            }

            _process.Dispose();
        }

        _process = null;
        _stdin = null;
        _startedAtUtc = DateTime.MinValue;
        Interlocked.Exchange(ref _consecutiveTimeouts, 0);
    }

    private TimeSpan CurrentReadTimeout()
    {
        if (_startedAtUtc != DateTime.MinValue && DateTime.UtcNow - _startedAtUtc <= ColdStartWindow)
        {
            return ColdStartReadTimeout;
        }

        return WarmReadTimeout;
    }

    private static string ResolveExecutable()
    {
        var configured = Environment.GetEnvironmentVariable("CLIAI_EXE");
        if (!string.IsNullOrWhiteSpace(configured))
        {
            return configured;
        }

        return OperatingSystem.IsWindows() ? "cliai.exe" : "cliai";
    }

    private sealed class PredictorBridgeRequest
    {
        public long Id { get; set; }

        public string Input { get; set; } = string.Empty;

        public string Cwd { get; set; } = string.Empty;

        public int Limit { get; set; }
    }

    private sealed class PredictorBridgeResponse
    {
        public long Id { get; set; }

        public List<PredictorCandidate>? Suggestions { get; set; }

        public string? Error { get; set; }
    }

    private sealed class PredictorCandidate
    {
        public string Command { get; set; } = string.Empty;
    }
}
