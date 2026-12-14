# Troubleshooting

## `noz open` hangs, or says "tmux is not responding"

noz reads live state from tmux on every command. If the tmux server is wedged,
those calls never return, so noz waits at most 5 seconds and then stops with an
error rather than guess (guessing "no such session" could create a duplicate).

The usual cause is a tmux plugin that runs a script on a timer. The known
case is `tmux-continuum` autosaving through `tmux-resurrect`: if one save hangs,
each later save starts another `save.sh` behind it. They can pile up into the
thousands and push load past 200.

Check:

```sh
ps -axo command | grep -c '[s]ave.sh'
```

Fix:

1. Kill the stuck processes: `pkill -f resurrect/scripts/save.sh`, then
   `pkill -f 'tmux list-panes -a'`.
2. If the terminal window is still stuck on an attach, close it and open a new
   one. The tmux server and its sessions survive.
3. Stop the cause: remove `tmux-continuum` from your `~/.tmux.conf` (noz
   rebuilds sessions from git worktrees with `noz restore`, so saved layouts
   are not needed), or set `@continuum-save-interval` to `0`. Restart the tmux
   server for the change to take effect.

## New panes and windows fail with "getcwd: cannot access parent directories"

The tmux server keeps the working directory of whatever process started it. If
that directory is later deleted (a removed worktree, say), tmux 3.7 ignores `-c`
and starts every new pane there, so each shell prints `shell-init: error
retrieving current directory` and `pwd` shows `.`. Binding keys with
`-c "#{pane_current_path}"` does not help.

noz now starts and attaches tmux from `$HOME`, and warns when it sees a server
in this state. To repair a running server without losing sessions:

```sh
# macOS
lldb --batch -p "$(tmux display -p '#{pid}')" -o "expr (int)chdir(\"$HOME\")" -o detach
# Linux
gdb -p "$(tmux display -p '#{pid}')" -batch -ex "call (int)chdir(\"$HOME\")"
```

Or restart tmux (`tmux kill-server`), then `noz restore`.
