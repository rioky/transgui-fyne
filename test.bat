@echo off
rem Run all tests via fixed bin\*.test.exe paths, so PortMaster remembers
rem one allow rule per package instead of prompting for a new random
rem go-build<random> temp path on every `go test ./...` run.
rem Usage: test.bat [package]   (package: i18n, model, rpc, ui — default: all)
setlocal EnableDelayedExpansion
cd /d "%~dp0"

if not exist bin mkdir bin || goto :fail

if /i "%~1"=="i18n" goto :one
if /i "%~1"=="model" goto :one
if /i "%~1"=="rpc" goto :one
if /i "%~1"=="ui" goto :one
if not "%~1"=="" (
  echo Unknown package "%~1" — use i18n, model, rpc, ui, or no argument for all.
  exit /b 2
)

call :run_pkg i18n || goto :fail
call :run_pkg model || goto :fail
call :run_pkg rpc || goto :fail
call :run_pkg ui || goto :fail
echo Done. All test packages passed.
exit /b 0

:one
call :run_pkg %~1
exit /b !errorlevel!

:run_pkg
rem Absolute output path (%~dp0), so a different cwd still lands on the
rem same bin\<pkg>.test.exe that PortMaster already remembers.
echo ==^> go test -c -o "%~dp0bin\%~1.test.exe" ./internal/%~1
go test -c -o "%~dp0bin\%~1.test.exe" ./internal/%~1
if errorlevel 1 exit /b 1
echo ==^> "%~dp0bin\%~1.test.exe"
"%~dp0bin\%~1.test.exe"
exit /b !errorlevel!
