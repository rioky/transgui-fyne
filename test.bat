@echo off
rem Run tests via fixed bin\*.test.exe paths, so PortMaster remembers
rem one allow rule per package instead of prompting for a new random
rem go-build<random> temp path on every `go test ./...` run.
rem Usage: test.bat [-v] [package] [pattern]
rem   package: i18n, model, rpc, ui, all (default: all)
rem   pattern: passed as -test.run <pattern> to the compiled test binary
rem   -v: passed as -test.v; may appear anywhere among the arguments
setlocal EnableDelayedExpansion
cd /d "%~dp0"

if not exist bin mkdir bin || goto :fail

set "PKG="
set "PATTERN="
set "VERBOSE_ARG="

:parse_args
if "%~1"=="" goto :parse_done
if /i "%~1"=="-v" goto :parse_verbose
if "%PKG%"=="" goto :parse_pkg
if "%PATTERN%"=="" goto :parse_pattern
echo Usage: test.bat [-v] [i18n^|model^|rpc^|ui^|all] [pattern]
exit /b 2

:parse_verbose
set "VERBOSE_ARG=-v"
shift
goto :parse_args

:parse_pkg
set "PKG=%~1"
shift
goto :parse_args

:parse_pattern
set "PATTERN=%~1"
shift
goto :parse_args

:parse_done

rem Normalize the package name to lower case so ./internal/<pkg> and the
rem bin\<pkg>.test.exe name are consistent regardless of argument case.
if "%PKG%"=="" goto :run_all
if /i "%PKG%"=="i18n" set "PKG=i18n"
if /i "%PKG%"=="model" set "PKG=model"
if /i "%PKG%"=="rpc" set "PKG=rpc"
if /i "%PKG%"=="ui" set "PKG=ui"
if /i "%PKG%"=="all" set "PKG=all"
if "%PKG%"=="i18n" goto :single
if "%PKG%"=="model" goto :single
if "%PKG%"=="rpc" goto :single
if "%PKG%"=="ui" goto :single
if "%PKG%"=="all" goto :run_all
echo Unknown package "%PKG%" - use i18n, model, rpc, ui, or all.
echo Usage: test.bat [-v] [i18n^|model^|rpc^|ui^|all] [pattern]
exit /b 2

:run_all
call :run_pkg i18n "%PATTERN%" %VERBOSE_ARG% || goto :fail
call :run_pkg model "%PATTERN%" %VERBOSE_ARG% || goto :fail
call :run_pkg rpc "%PATTERN%" %VERBOSE_ARG% || goto :fail
call :run_pkg ui "%PATTERN%" %VERBOSE_ARG% || goto :fail
echo Done. All test packages passed.
exit /b 0

:single
call :run_pkg "%PKG%" "%PATTERN%" %VERBOSE_ARG% || goto :fail
echo Done. All test packages passed.
exit /b 0

:fail
exit /b 1

:run_pkg
rem %~1 = package, %~2 = -test.run pattern (may be empty), %~3 = -v or empty.
rem Absolute output path (%~dp0), so a different cwd still lands on the
rem same bin\<pkg>.test.exe that PortMaster already remembers.
echo ==^> go test -c -o "%~dp0bin\%~1.test.exe" ./internal/%~1
go test -c -o "%~dp0bin\%~1.test.exe" ./internal/%~1
if errorlevel 1 exit /b 1
if not "%~2"=="" (
  if /i "%~3"=="-v" (
    echo ==^> "%~dp0bin\%~1.test.exe" -test.run "%~2" -test.v
    "%~dp0bin\%~1.test.exe" -test.run "%~2" -test.v
  ) else (
    echo ==^> "%~dp0bin\%~1.test.exe" -test.run "%~2"
    "%~dp0bin\%~1.test.exe" -test.run "%~2"
  )
) else (
  if /i "%~3"=="-v" (
    echo ==^> "%~dp0bin\%~1.test.exe" -test.v
    "%~dp0bin\%~1.test.exe" -test.v
  ) else (
    echo ==^> "%~dp0bin\%~1.test.exe"
    "%~dp0bin\%~1.test.exe"
  )
)
exit /b !errorlevel!
