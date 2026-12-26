@echo off
rem Build transgui-fyne on Windows: tests + desktop binary, and
rem Android APK if the fyne CLI + Android SDK/NDK are available.
rem
rem Usage:
rem   build.bat            desktop only
rem   build.bat android    also build the APK (requires fyne CLI, SDK, NDK)
rem
rem Version: internal\ui\version.go (Version = "0.1.0"). Bump it and
rem tag the repo v0.1.0 before releasing. See README "Releases".
setlocal
cd /d "%~dp0"

echo ==^> go test ./...
go test ./... || goto :fail
echo ==^> go vet ./...
go vet ./... || goto :fail
echo ==^> go build -o transgui-fyne.exe .
go build -o transgui-fyne.exe . || goto :fail

if /i "%~1"=="android" (
  where fyne >nul 2>&1 || (
    echo fyne CLI not found ^(go install fyne.io/tools/cmd/fyne@latest^) -- skipping APK
    goto :done
  )
  if not defined ANDROID_HOME if not defined ANDROID_SDK_ROOT (
    echo ANDROID_HOME not set -- skipping APK
    goto :done
  )
  if not defined ANDROID_NDK_HOME (
    echo ANDROID_NDK_HOME not set -- skipping APK
    goto :done
  )
  echo ==^> fyne package -os android -app-id net.rioky.transgui.fyne -icon icon.png
  fyne package -os android -app-id net.rioky.transgui.fyne -icon icon.png || goto :fail
)

:done
echo Done. Desktop binary: transgui-fyne.exe
exit /b 0

:fail
echo Build failed.
exit /b 1
