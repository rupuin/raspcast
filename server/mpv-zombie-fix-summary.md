# mpv lifecycle: zombie fix

## Confirmed issue

Unplayable replacement URLs left **zombies**, not idle players: mpv exited, but the backend never collected its exit with `Wait()`.

## Current refactor

- `process.go`: launches idle mpv without a URL, starts exactly one `Wait()` observer, stores its result, then closes `done`. Forced cleanup kills and awaits that same observer; already-finished processes are accepted.
- `session.go`: owns the process wrapper and IPC connection. Failed IPC setup triggers process cleanup and preserves both startup and cleanup errors.
- **Not integrated yet:** Controller still uses the old runtime path. Lifecycle behavior still needs tests.

## Intended behavior

- Load every URL through `loadfile ... replace`; reuse a healthy idle process, including after media-loading failure.
- UI Stop sends `stop`; session/backend shutdown sends `quit`, awaits completion, and kills only as fallback.
- Media failure, IPC disconnection, and process exit are separate events. A socket write succeeding does not prove media loaded or even that mpv accepted the command.

## Next

- Finish Session’s communication and shutdown API; integrate it into Controller and propagate media/process failures upstream.
- Test natural exit, already-exited cleanup, failed IPC startup, and backend shutdown. Verify PID reuse across valid/invalid URLs and UI Stop, with no zombies left behind.
