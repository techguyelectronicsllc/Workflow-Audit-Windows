# Workflow Audit 0.3.1

The Windows app runs a visible, manually started audit on one device.
Aggregate session data is embedded into a standalone HTML report with no
remote dependencies. The browser demo simulates activity. No AI provider is
contacted. The optional brief is reviewed and copied manually.

## Build

The embedded desktop/report.html is ready to compile. To modify it, edit
layout.html, audit.css, insights.js or app.js, then run the assembly script.
The app uses Go standard library packages only. The distributed x64 pilot
was cross-compiled with Go 1.26.12 and CGO disabled.

In the source directory with Python and Go installed, run these commands
from a Windows PowerShell terminal.

```powershell
python assemble.py
Set-Location desktop
go test -count=1 ./...
go vet ./...
go build -trimpath -buildvcs=false -ldflags="-H=windowsgui" -o WorkflowAudit.exe .
```

For a cross-build, run the tests on your host first and set GOOS=windows,
GOARCH=amd64 and CGO_ENABLED=0 for vet and build.

## Data and test fixture

The report.go Session struct contains the selected role, planned and elapsed seconds,
paused seconds, end reason, per-app aggregates and return counts. The
recorder checks approved executable basenames in memory. Its allowlist
lives in timing.go. Unrecognized app names are never exported. A return
uses only the last two distinct app labels. No raw timeline is stored.

To generate a synthetic browser test, set WORKFLOW_TEST_EXPORT to a
new .html path and run go test -count=1 . in desktop. Clear the variable
afterward. Expect a 10-minute schedule, 7m 40s elapsed, 60s paused, 6m 40s
in focus, 7 returns, and Outlook open without a visit.

## Session controls

The recorder shows two setup paths at launch. It reads no settings file.
An employee chooses a duration with a 60-minute default. An employer
chooses a duration with a 480-minute default and confirms a four-digit
session PIN. Either role can choose any whole duration from 1 to 480
minutes. The deadline uses elapsed time including pauses.

The four PIN digits are kept only as temporary app state. They never
enter the Session export. The app checks the PIN on employer early
completion and a normal window close. This is an in-app control with
no account authentication, OS-level enforcement or report encryption.

Minimizing switches the visibility check to a separate movable status
strip and preserves the current timer state. The Win32 window icons and
a taskbar overlay reflect recording and paused states. Locking the session,
sleep and loss of the visible indicator can trigger a protective pause.
Resume requires a user action. The desktop program runs on the Windows
UI thread. The independent browser demonstration uses fictional data.

## Saving and opening a review

The Windows summary has an optional Open after saving checkbox. The
default is off. The recorder calls ShellExecuteW on the exact local HTML
path after the file has been written and closed. A launch failure is
reported separately from a save failure. The test suite uses temporary
files and a simulated launcher to check both outcomes, cancellation and
duplicate filenames. Verify the Windows file association on a test PC.

The optional browser preview and HTML download use the same Blob. The
browser cannot confirm download completion or expose the on-disk path.
A blocked new tab leaves the download request intact. The checkbox state
is local to the page and is excluded from report data and print output.

## Release checks

Local tests cover PIN validation, normal and early completion, pauses,
reminders, visibility, sampling, program grouping, icon rasterization and
report serialization. The x64 Windows build and static checks were run
on a Linux host. Chromium checks cover the two demo setup paths, timing,
minimize and restore, PIN prompts, PDF output, report filters, reviewed
copies, savings assumptions and a synthetic native export.

The native Windows interface requires testing on real hardware. Check the
two paths in Start_Here.txt. Verify the taskbar overlay and status strip,
including high DPI, more than one monitor, lock and sleep, sound preferences,
normal closing, the deadline inside the PIN prompt and restoring from the
strip. Review and sign the build before wider deployment.
