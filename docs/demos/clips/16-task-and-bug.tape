# 16-task-and-bug: a task moved and a bug filed, each by one command (for still pictures).
#
# Run by film.sh, which makes the project and the environment first.
Output "16-task-and-bug.mp4"
Set Shell "bash"
Set FontFamily "DejaVu Sans Mono"
Set FontSize 24
Set Width 1280
Set Height 760
Set Padding 28
Set Margin 0
Set Theme { "name": "Bonsai", "black": "#191e21", "red": "#ff6f62", "green": "#2fd08c", "yellow": "#f2c14e", "blue": "#7ab7ff", "magenta": "#c9a2ff", "cyan": "#6fd6d6", "white": "#eef1ee", "brightBlack": "#8b9590", "brightRed": "#ff6f62", "brightGreen": "#2fd08c", "brightYellow": "#f2c14e", "brightBlue": "#7ab7ff", "brightMagenta": "#c9a2ff", "brightCyan": "#6fd6d6", "brightWhite": "#ffffff", "background": "#191e21", "foreground": "#eef1ee", "selection": "#33403a", "cursor": "#2fd08c" }
Set TypingSpeed 28ms
Set PlaybackSpeed 1

Hide
Type "export PS1='$ '; cd $CLIP_PROJECT"
Enter
Sleep 3s
Type "clear"
Enter
Show

Type "bonsai task move T-0002 running --yes"
Enter
Sleep 3s
Type "bonsai bug add --title 'The page forgets the dark mode switch' --area settings"
Enter
Sleep 3s
Type "bonsai bug list"
Enter
Sleep 4s
