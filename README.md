# POMODORO TUI

A simple pomodoro terminal application built using Golang and BubbleTea.



https://github.com/user-attachments/assets/9a3a47ce-22b5-4e55-98a9-838280198937



## Compile

To compile and start using the application run:

```bash
go build
mv ./pomodoro ~/.local/bin # or /usr/local/bin or any other /bin directory defined on $PATH
```

## Usage

This is a tiny application with a few features:

1. notifications
2. arguments via CLI
3. keyboard commands

### Notifications

For notifications, make sure you're system allows it. I was using i3 by the way, and it was not configured. So I setup using `dunst` and `libnotify`, and it worked fine.

### Arguments

In the CLI you can use the following arguments:

| argument | type            | example | meaning |
|----------|-----------------|---------|---------|
| `-focus` | `time.Duration` | `10s`   | Focus time span |
| `-relax` | `time.Duration` | `10s`   | Relax time span |
| `-focusFirst` | `bool`     | `true`  | Whether should the program start counting from `focus` to `relax` of vice versa |
| `-help`       |            |         | Show commands description |

### Keyboard commands

During the session, you can hit these following keys to do some actions:

| keybind           | command |
|-------------------|---------|
| `ESC` or `Ctrl+C` | Quit    |
| `Space`           | Stop or Resume timer |
| `BackSpace`       | Restart current timer |
| `Ctrl+N`          | Go to the next session (Relax to Focus, Focus to Relax) |
