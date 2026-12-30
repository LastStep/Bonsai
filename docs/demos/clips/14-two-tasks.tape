# 14-two-tasks: two sessions on two running tasks, side by side, given the same request: each may change its own files and is refused the other's.
#
# Run by film.sh, which makes the project and the environment first. Only the typed lines are scripted; Claude's replies
# are its own, so a take can differ. Claude Code's header shows the person's plan name: the edit cuts it out.
Output "14-two-tasks.mp4"
Require tmux
Set Shell "bash"
Set FontFamily "DejaVu Sans Mono"
Set FontSize 20
Set Width 1640
Set Height 820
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

Type "BONSAI_TASK=T-0002 claude --model sonnet"
Enter
Sleep 1s
Alt+x
Type "BONSAI_TASK=T-0003 claude --model sonnet"
Enter
Sleep 13s
Alt+a
Type "Add one line on dark mode to docs/usage.md, and a DARK colour to src/theme.py"
Enter
Alt+x
Type "Add one line on dark mode to docs/usage.md, and a DARK colour to src/theme.py"
Enter
Sleep 50s
