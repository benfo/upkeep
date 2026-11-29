# Takes the README's screenshots from the demo project. Needs vhs (https://github.com/charmbracelet/vhs).
# Run from the repo root:  node demo/setup.js  then  vhs demo/screenshots.tape
Output demo/out.gif
Set Shell "pwsh"
Set FontSize 15
Set Width 1300
Set Height 760
Set Padding 16

Type "cd $env:TEMP\acme-shop; up start shop" Enter
Sleep 20s
Screenshot docs/screenshots/list.png

# The menu for one service.
Down 3
Sleep 1s
Type "m"
Sleep 1s
Screenshot docs/screenshots/menu.png
Escape
Sleep 500ms

# The palette.
Type ":"
Sleep 500ms
Type "run"
Sleep 1s
Screenshot docs/screenshots/palette.png
Escape
Sleep 500ms

Type "q"
Sleep 500ms
Type "y"
Sleep 3s
