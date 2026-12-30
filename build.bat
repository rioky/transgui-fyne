@echo off
rem Build transgui-fyne on Windows: tests + desktop binary, and
rem Android APK if the fyne CLI + Android SDK/NDK are available.
rem
rem Usage:
rem   build.bat            desktop only
rem   build.bat android    also build the APK (requires fyne CLI, SDK, NDK)
rem   build.bat installer  also build the Inno Setup installer (requires ISCC)
rem
rem Version: internal\ui\version.go (Version = "0.2.7"). Bump it and
rem tag the repo v0.2.7 before releasing. See README "Releases".
setlocal EnableDelayedExpansion
cd /d "%~dp0"

rem Compile test binaries once to fixed bin\ paths and run them directly,
rem so PortMaster (and other firewalls) remember one allow rule per package
rem instead of prompting for a new random go-build<random> temp path every run.
if not exist bin mkdir bin || goto :fail
echo ==^> go test -c -o %~dp0bin\i18n.test.exe ./internal/i18n
go test -c -o %~dp0bin\i18n.test.exe ./internal/i18n || goto :fail
echo ==^> go test -c -o %~dp0bin\model.test.exe ./internal/model
go test -c -o %~dp0bin\model.test.exe ./internal/model || goto :fail
echo ==^> go test -c -o %~dp0bin\rpc.test.exe ./internal/rpc
go test -c -o %~dp0bin\rpc.test.exe ./internal/rpc || goto :fail
echo ==^> go test -c -o %~dp0bin\ui.test.exe ./internal/ui
go test -c -o %~dp0bin\ui.test.exe ./internal/ui || goto :fail
echo ==^> %~dp0bin\i18n.test.exe
%~dp0bin\i18n.test.exe || goto :fail
echo ==^> %~dp0bin\model.test.exe
%~dp0bin\model.test.exe || goto :fail
echo ==^> %~dp0bin\rpc.test.exe
%~dp0bin\rpc.test.exe || goto :fail
echo ==^> %~dp0bin\ui.test.exe
%~dp0bin\ui.test.exe || goto :fail
echo ==^> go vet ./...
go vet ./... || goto :fail
rem Desktop build. Prefer `fyne package -os windows`: it embeds the
rem icon as RT_ICON/RT_GROUP_ICON (file icon + pinned taskbar, even
rem while the app is closed) and uses -H windowsgui (no separate
rem empty console window). Plain `go build` has no icon resource,
rem so the app.SetIcon at runtime only helps while it is running.
for /f "tokens=4 delims= " %%a in ('findstr /C:"const Version" internal\ui\version.go') do set "VERSION=%%a"
set "VERSION=%VERSION:"=%"
rem Numeric build number (major*10000+minor*100+patch) so fyne
rem package sets a real, increasing versionCode/versionName: without
rem it every APK is 0.0.1 build 1, and Android may treat an
rem "update" as a reinstall (data wiped) instead of an upgrade.
set "APP_BUILD="
if not "%VERSION%"=="" for /f "tokens=1,2,3 delims=." %%a in ("%VERSION%") do set /a APP_BUILD=%%a*10000+%%b*100+%%c
set "APP_ARGS="
if not "%VERSION%"=="" set "APP_ARGS=-app-version %VERSION%"
if not "%APP_BUILD%"=="" set "APP_ARGS=%APP_ARGS% -app-build %APP_BUILD%"
where fyne >nul 2>&1
if errorlevel 1 goto :plain-build
echo ==^> fyne package -os windows -icon icon.png %APP_ARGS% -app-id net.rioky.transgui.fyne
fyne package -os windows -icon icon.png %APP_ARGS% -app-id net.rioky.transgui.fyne || goto :fail
goto :desktop-done
:plain-build
echo ==^> go build -ldflags "-H windowsgui" -o transgui-fyne.exe .
go build -ldflags "-H windowsgui" -o transgui-fyne.exe . || goto :fail
:desktop-done

if /i "%~1"=="installer" (
  call setup\windows\make_installer.bat || goto :fail
  goto :done
)

if /i "%~1"=="android" (
  where fyne >nul 2>&1 || (
    echo fyne CLI not found ^(go install fyne.io/tools/cmd/fyne@latest^) -- skipping APK
    goto :done
  )
  if not defined ANDROID_HOME if not defined ANDROID_SDK_ROOT (
    if exist "%LOCALAPPDATA%\Android\Sdk\" (
      set "ANDROID_HOME=%LOCALAPPDATA%\Android\Sdk"
      echo Detected Android SDK at %LOCALAPPDATA%\Android\Sdk ^(auto-detected^)
    )
  )
  if not defined ANDROID_HOME if defined ANDROID_SDK_ROOT set "ANDROID_HOME=%ANDROID_SDK_ROOT%"
  if not defined ANDROID_HOME (
    echo ANDROID_HOME not set -- skipping APK ^(set ANDROID_HOME to the Android SDK directory^)
    goto :done
  )
  if not defined ANDROID_NDK_HOME (
    set "NDK_BEST="
    for /d %%D in ("!ANDROID_HOME!\ndk\*") do if "%%~fD" GTR "!NDK_BEST!" set "NDK_BEST=%%~fD"
    if defined NDK_BEST set "ANDROID_NDK_HOME=!NDK_BEST!"
  )
  if not defined ANDROID_NDK_HOME (
    echo ANDROID_NDK_HOME not set -- skipping APK ^(set ANDROID_NDK_HOME to an NDK directory under !ANDROID_HOME!\ndk^)
    goto :done
  )
  echo Android SDK: !ANDROID_HOME! NDK: !ANDROID_NDK_HOME!
  echo ==^> fyne package -os android -app-id net.rioky.transgui.fyne -icon icon.png %APP_ARGS%
  fyne package -os android -app-id net.rioky.transgui.fyne -icon icon.png %APP_ARGS% || goto :fail
)

:done
echo Done. Desktop binary: transgui-fyne.exe
exit /b 0

:fail
echo Build failed.
exit /b 1
