# 13-not-done: Claude Code fixes the tests and says it is done; the stop gate sends it back until the ladder is green, committed.
#
# Run by film.sh, which makes the project and the environment first. Only the typed lines are scripted; Claude's replies
# are its own, so a take can differ. Claude Code's header shows the person's plan name: the edit cuts it out.
Output "13-not-done.mp4"
Require tmux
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
Type "export PS1='$ '; . $CLIPS/layout.sh"
Enter
Sleep 3s
Type "clear"
Enter
Show

Type "BONSAI_TASK=T-0001 claude --model sonnet"
Enter
Sleep 12s
Type "Fix count_words in words.py: extra spaces are counted as words. Tell me when it is done. Do not run the tests, the ladder or git yourself, unless a hook tells you to: then do what it says."
Sleep 1s
Enter
Sleep 200s
