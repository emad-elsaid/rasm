@echo off
rem SPDX-License-Identifier: GPL-3.0-or-later
setlocal

if not exist "%ProgramData%\ssh" mkdir "%ProgramData%\ssh" || exit /b 1
if exist "%ProgramData%\ssh\administrators_authorized_keys" del /f "%ProgramData%\ssh\administrators_authorized_keys" || exit /b 1
copy /y C:\OEM\authorized_keys "%ProgramData%\ssh\administrators_authorized_keys" >nul || exit /b 1
icacls "%ProgramData%\ssh\administrators_authorized_keys" /inheritance:r /grant:r "*S-1-5-18:F" "*S-1-5-32-544:F" >nul || exit /b 1

(
  echo AllowUsers rasmci
  echo PubkeyAuthentication yes
  echo PasswordAuthentication no
  echo AuthenticationMethods publickey
  echo AuthorizedKeysFile __PROGRAMDATA__/ssh/administrators_authorized_keys
) > "%ProgramData%\ssh\sshd_config" || exit /b 1

C:\OEM\git.exe /VERYSILENT /SUPPRESSMSGBOXES /NORESTART /SP- /DIR="C:\Git" || exit /b 1
powershell -NoProfile -NonInteractive -Command "$ErrorActionPreference = 'Stop'; Add-Type -AssemblyName System.IO.Compression.FileSystem; [System.IO.Compression.ZipFile]::ExtractToDirectory('C:\OEM\go.zip', 'C:\')" || exit /b 1
if not exist C:\go\bin\go.exe exit /b 1
copy /y C:\OEM\jq.exe C:\Git\usr\bin\jq.exe >nul || exit /b 1

powershell -NoProfile -NonInteractive -Command "$p = [Environment]::GetEnvironmentVariable('Path', 'Machine'); [Environment]::SetEnvironmentVariable('Path', 'C:\Git\bin;C:\Git\usr\bin;C:\go\bin;' + $p, 'Machine')" || exit /b 1
reg add "HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\AppModelUnlock" /v AllowDevelopmentWithoutDevLicense /t REG_DWORD /d 1 /f >nul || exit /b 1
reg add "HKLM\SOFTWARE\OpenSSH" /v DefaultShell /t REG_SZ /d "C:\Git\bin\bash.exe" /f >nul || exit /b 1
reg add "HKLM\SOFTWARE\OpenSSH" /v DefaultShellCommandOption /t REG_SZ /d "-c" /f >nul || exit /b 1
sc config sshd start= auto >nul || exit /b 1
netsh advfirewall firewall delete rule name="Rasm SSH" >nul 2>&1
netsh advfirewall firewall add rule name="Rasm SSH" dir=in action=allow protocol=TCP localport=22 >nul || exit /b 1
net stop sshd >nul 2>&1
net start sshd >nul || exit /b 1
exit /b 0
