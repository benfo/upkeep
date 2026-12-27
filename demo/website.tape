# Records the video on the website (website/). Needs vhs (https://github.com/charmbracelet/vhs).
# Record with the released version, so the video shows what people can install.
# Run from the repo root:  node demo/setup.js  then  vhs demo/website.tape
Output website/public/demo.mp4
Set Shell "pwsh"
Set FontSize 18
Set Width 1300
Set Height 760
Set Padding 20
Set Framerate 24

# Suggestions are off so that commands from the recorder's own history do not show.
Hide
Type "Set-PSReadLineOption -PredictionSource None; cd $env:TEMP\acme-shop; function prompt { 'acme-shop> ' }; clear" Enter
Sleep 4s
Show

Sleep 500ms
Type@70ms "up start shop"
Sleep 400ms
Enter
Sleep 9s

# One service's own log, then back to all of them.
Down 3
Sleep 3s
Up 3
Sleep 2s

# Close the list, leaving the services running, and open it again. Nothing here prints the
# project's path, which would put the recorder's user name in the video.
Type "d"
Sleep 3s
Type@70ms "up"
Sleep 400ms
Enter
Sleep 5s

Hide
Type "q"
Sleep 500ms
Type "y"
Sleep 3s
