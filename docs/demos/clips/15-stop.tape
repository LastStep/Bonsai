# 15-stop: a session works through a list of files; the person, in the lower pane, stops its task, and its next step is refused.
#
# Run by film.sh, which makes the project and the environment first. Only the typed lines are scripted; Claude's replies
# are its own, so a take can differ. Claude Code's header shows the person's plan name: the edit cuts it out.
Output "15-stop.mp4"
Require tmux
Set Shell "bash"
Set FontFamily "DejaVu Sans Mono"
Set FontSize 22
Set Width 1280
Set Height 860
Set Padding 28
Set Margin 0
Set Theme { "name": "Bonsai", "black": "#191e21", "red": "#ff6f62", "green": "#2fd08c", "yellow": "#f2c14e", "blue": "#7ab7ff", "magenta": "#c9a2ff", "cyan": "#6fd6d6", "white": "#eef1ee", "brightBlack": "#8b9590", "brightRed": "#ff6f62", "brightGreen": "#2fd08c", "brightYellow": "#f2c14e", "brightBlue": "#7ab7ff", "brightMagenta": "#c9a2ff", "brightCyan": "#6fd6d6", "brightWhite": "#ffffff", "background": "#191e21", "foreground": "#eef1ee", "selection": "#33403a", "cursor": "#2fd08c" }
Set TypingSpeed 28ms
Set PlaybackSpeed 1

Hide
Type "export PS1='$ '; . $CLIPS/layout.sh"
Enter
Sleep 3s
Type "clear"
Enter
Show

Type "BONSAI_TASK=T-0003 claude --model sonnet"
Enter
Sleep 13s
Type "Write src/red.py, src/blue.py, src/teal.py, src/pink.py, src/gold.py, src/gray.py, src/lime.py and src/navy.py, one file at a time: three shades of the colour in each"
Enter
Sleep 9s
Alt+x
Type "bonsai stop T-0003 --why 'wrong approach, wait for me'"
Sleep 500ms
Enter
Sleep 30s
