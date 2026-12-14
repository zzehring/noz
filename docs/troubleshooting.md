# Troubleshooting

## `noz open` hangs, or says "tmux is not responding"

noz reads live state from tmux on every command. If the tmux server is wedged,
those calls never return, so noz waits at most 5 seconds and then stops with an
error. It does not guess: treating a hang as "no such session" could create a
duplicate.

The usual cause is a tmux plugin that runs a script on a timer. The known
case is `tmux-continuum` autosaving through `tmux-resurrect`: if one save hangs,
each later save starts another `save.sh` behind it. They can pile up into the
thousands and push the load average past 200.

Check how many are running:

```sh
pgrep -fc 'resurrect/scripts/save.sh'
```

To fix it:

1. Kill the stuck saves, and the `tmux list-panes -a` and `tmux show-option`
   helpers they spawn: `pkill -f resurrect/scripts/save.sh`, then
   `pkill -f 'tmux list-panes -a'`. Look first with `pgrep -fl` if you run
   those tmux commands yourself.
2. If a terminal window is still stuck on an attach, close it and open a new
   one. The tmux server and its sessions survive.
3. Stop the cause. Remove `tmux-continuum` from your `~/.tmux.conf` (noz
   rebuilds sessions from git worktrees with `noz restore`, so saved layouts
   are not needed), or set `@continuum-save-interval` to `0`. The change takes
   effect when the tmux server restarts, which ends every session in it;
   `noz restore` brings them back.

## New panes and windows fail with "getcwd: cannot access parent directories"

The tmux server keeps the working directory of whatever process started it. If
that directory is later deleted (a removed worktree, say), tmux 3.7 (the
version this was tested on) ignores `-c` and starts every new pane in the
deleted directory. Each shell prints `shell-init: error retrieving current
directory`, and `pwd` shows `.`. Binding keys with `-c "#{pane_current_path}"`
does not help once the server is in this state.

noz starts and attaches tmux from `$HOME` so it doesn't cause this, and warns
when it sees a server already in this state. The simplest repair is to restart
tmux (`tmux kill-server`), then run `noz restore`. That ends every session in
the server.

To repair a running server without losing sessions, you can attach a debugger
to it and change its directory. Only do this if you are comfortable with it:
the attach pauses the server for a moment, a mistake can crash it (and with it
every session), and it needs permission to debug a process.

```sh
# macOS (may prompt for developer-tools access)
lldb --batch -p "$(tmux display -p '#{pid}')" -o "expr (int)chdir(\"$HOME\")" -o detach

# Linux (needs ptrace permission: run as root, or set
# /proc/sys/kernel/yama/ptrace_scope to 0, which Ubuntu sets to 1 by default)
gdb -p "$(tmux display -p '#{pid}')" -batch -ex "call (int)chdir(\"$HOME\")"
```

New panes then start in the right directory. Panes that were already open keep
their old shell.
