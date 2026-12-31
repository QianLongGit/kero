# Changelog

## 2.3.43

- **Sort the Files tab** by name or modification time, ascending or
  descending. Folders stay first, and a folder's time follows its newest
  file, leaving out VCS, SDK, dependency and package-manager trees such
  as `.git`, `node_modules`, `vendor`, `target`, and their caches. The
  choice is global and remembered across restarts. The listing runs in
  each machine's daemon — update remote hosts (`kero hosts install
  <name>`) to get the sort there too.

## 2.3.42

- **Agents that started before Kero's hook was installed now bind to
  their session too**: any of their later events (a prompt, a stop)
  does what their missing SessionStart would have, so they show up
  and stay clickable in the sidebar instead of staying anonymous.
  The fix lives in each machine's own daemon — update the remote
  host (`kero hosts install <name>`) to get it there.

## 2.3.41

- **Export and import your data** between computers: `kero export`
  writes a single JSON file with every host, every setting that
  differs from the default, and agents.toml; `kero import` and a new
  Settings › Transfer page preview the merge before applying it —
  hosts upsert by name, settings apply key by key, and the six keys
  that hold machine-local paths (scp and rsync paths, pinned apps,
  and the like) are filtered on both ends so a Mac's brew paths
  never reach a Windows box. Sessions need no export: they live on
  each remote host, and connecting from the new computer shows them
  all.
- **Windows installers** join every release: NSIS cross-compiles
  them on the build machine, so `kero-setup-2.3.41-<arch>.exe`,
  install.ps1, and SHA256SUMS are published alongside the other
  assets and `irm … | iex` installs Kero on Windows in one line.

## 2.3.40

- **Download by Path** in a remote host's Files view: a button on
  the root row and an item in its label's menu open a small dialog
  that takes a path relative to the current directory, absolute, or
  from `~` — a path that isn't there is refused inline in red
  without closing, files land through the save dialog and folders
  through the folder picker, and all three transfer modes (builtin,
  scp, rsync) carry it unchanged.

## 2.3.39

- A chosen row of the Files view is readable again: its text now
  picks, from white, the card and the theme's own text, whichever
  stands off the accent best, and a git-ignored or error row drops
  its dimming while it stays chosen — on every theme, Ghostty's
  included.
- **Wrap long lines** in the viewer's files and diffs, from the Wrap
  Lines button above them or Settings › General (`wrap-lines`),
  rather than scrolling them sideways.
- Drag a file or folder from the Files view onto a pane to type its
  path, quoted for the pane's shell. A row's menu also gains Reveal
  in Finder, Copy Path, Copy Relative Path and Send to the Agent,
  which types the path without pressing Return.
- Files and folders dropped from Finder or Explorer onto the Files
  view are copied into the folder they land on, asking before
  replacing a name that is already there — this computer, for now.
- Updating Kero over an SSH bridge no longer loses the saved
  sessions, a session whose panes can't be restored is kept rather
  than dropped, and a pane that wakes to a broken shell is kept too,
  and comes back on the next start. Hosts get these with their next
  update.
- Pasting a JPEG, GIF or WebP image into a pane on a remote host
  uploads it there, as a PNG already did, and a file dropped on the
  pane is uploaded too, rather than typing this computer's path.
- Hovering a session in the sidebar shows a close button on it, and
  double-clicking the sidebar's empty space starts a session, as
  <kbd>⌘</kbd> <kbd>T</kbd> does.
- **New sessions start in** takes a folder of your own (Custom…), as
  `new-session-directory = ~/Developer` does; a folder that is gone
  starts sessions in home.
- **Badge the Dock icon** can also count the finished sessions you
  haven't looked at yet (`dock-badge = waiting-and-unread`), or be
  turned off.
- `font-zoom = false` stops <kbd>⌘</kbd>-scroll and its kin from
  changing the font size, and **window-padding-color** picks what the
  padding around a terminal's text shows.
- On macOS, <kbd>⌥</kbd><kbd>←</kbd> and <kbd>⌥</kbd><kbd>→</kbd>
  move the shell's cursor by a word, and <kbd>⌘</kbd>-clicking a link
  that wraps onto the next row opens the whole link.
- Kero knows **CodeBuddy Code** and **PiG** as agents: when they
  work, wait or need you shows in the sidebar, and their
  conversations resume after kerod restarts.
- A wide zsh prompt, such as Powerlevel10k's, no longer leaves copies
  of itself behind when the window is resized.
- Streaming sessions take less memory in the app and in kerod, and
  `KERO_HEAP_PROFILE=1` writes heap profiles for reports of high use.
- On a Linux host with glibc older than 2.28, installing the server
  build stops with a message that says so, rather than installing a
  server whose sessions fail to start.

## 2.3.38

- scp moves work again on OpenSSH 9 and newer, which copies through
  SFTP: there the quotes Kero put around remote paths landed in them
  as literal characters, and every move ended in "No such file". The
  quotes are gone.
- rsync moves now stand on GNU rsync 3.1 or newer at both ends —
  Apple's bundled openrsync doesn't speak the flags Kero passes. A
  missing or too-old one, on this machine or on the host, stops the
  move with a notice that says which end and what to do, rather than
  failing halfway through.
- **scp path** and **rsync path** in Settings › General name the
  binaries to run. Left empty, Kero finds them itself — past PATH,
  into Homebrew's /opt/homebrew/bin, which the app as launched from
  the Finder doesn't see — writes what it found into the field, and
  takes a path you type over it.

## 2.3.37

- **Transfer files with** in Settings › General (`files-transfer`) picks
  what the Files view moves files to and from a host by: **Kero**'s own
  transfer, or **scp** or **rsync** connecting from this machine, past
  the host's Kero — a shorter road that makes long moves faster. A host
  without rsync stops the move with a notice, not a quiet fallback; scp
  and rsync write over a file that is already there, where Kero's own
  keeps both by renaming; and a host reached without ssh, or a Windows
  one, stays with Kero's own transfer.

## 2.3.36

- **Reorder projects** in the sidebar: drag a project's header up or
  down, or pick Move Up, Move Down, Move to Top or Move to Bottom in
  its menu. `kero projects move <project> <position|top|bottom|up|down>`
  does it from scripts. The order now lives with the daemon: it stays
  across restarts, every client sees the same one, and an order the
  app had kept on its own moves across once.
- Teach Kero an agent it doesn't know, or fix the rules of one whose
  screen changed, in `agents.toml` beside the configuration file: an
  `[[agents]]` table each, with rules as herdr's manifests have them.
  `kero config check` reports an agent that is wrong, and the others
  still load. Hosts read it with their next update.
- **Session count** in Settings › General (`sidebar-session-count`)
  hides the number beside each project's name in the sidebar, for a
  sidebar that shows only what needs you. Thanks @Binaryify
- **Cell width** in Settings › Terminal (`cell-width`) widens or narrows
  the terminal's columns, from 0.8× to 2×, without changing the text's
  size or the rows' height: `1.03` adds a little space between
  characters, `0.95` takes a little away. Cells take whole pixels, so
  small steps can look uneven. Thanks @iFwu
- In shells that mark their prompts (OSC 133), such as fish,
  <kbd>⌥</kbd>/<kbd>Alt</kbd>-click on the prompt moves its cursor to
  the clicked spot.
- On macOS, CJK punctuation stays inside its cells: kerning is off
  unless **Font features** (`font-feature`) names `kern`.
- On Linux, Kero no longer draws its own minimize, maximize and close
  buttons where the desktop's title bars have none: under tiling
  compositors such as Hyprland and Sway, where the button layout
  (`gtk-decoration-layout`) is empty, as on i3, and under KWin on
  Wayland, whose title bar has its own. `KERO_WINDOW_CONTROLS=1` or `0`
  shows or hides them anyway.

## 2.1.36

- **New sessions start in** in Settings › General takes a folder of your
  own (Custom…), as `new-session-directory = ~/Developer` does, besides
  current, project and home. A folder that is gone starts sessions in
  home, as do other hosts.
- Drag a file or folder from the Files tab onto a pane to type its path,
  quoted for the pane's shell. A row's menu also has Reveal in Finder,
  Copy Path, Copy Relative Path and Send to the Agent, which types the
  path without pressing Return. Thanks @joei4cm
- Files and folders dropped from Finder or Explorer on the Files tab are
  copied into the folder they land on, asking before replacing a name
  already there. This works on this computer only, for now.
- Double-click the sidebar's empty space to start a session, as
  <kbd>⌘</kbd><kbd>T</kbd> does.
- **Badge the Dock icon** in Settings › Notifications can also count the
  finished sessions you haven't looked at yet (`dock-badge =
  waiting-and-unread`), or be turned off. `dock-badge = true` and
  `false` keep working. Thanks @joei4cm
- `font-zoom = false` stops <kbd>⌘</kbd>-scroll, <kbd>⌘</kbd><kbd>=</kbd>,
  <kbd>⌘</kbd><kbd>-</kbd>, <kbd>⌘</kbd><kbd>0</kbd> and the View menu
  from changing the font size. Thanks @bwangll
- Kero knows **CodeBuddy Code** and **PiG** as agents: the sidebar shows
  when they work, wait or need you, `kero skill setup` installs their
  hook, and their conversations resume after kerod restarts.
  Thanks @joei4cm
- A wide zsh prompt, such as Powerlevel10k's, no longer leaves copies of
  itself behind when the window is resized.
- <kbd>⌘</kbd>-clicking a link that wraps onto the next row opens the
  whole link.
- On a Linux host with glibc older than 2.28, installing the server
  build stops with a message that says so, rather than installing a
  server whose sessions fail to start. Thanks @joei4cm
- Streaming sessions allocate less memory in the app and in kerod, and
  `KERO_HEAP_PROFILE=1` writes heap profiles to the temporary directory,
  at exit and on `kill -USR1`, for reports of high memory use.
  Thanks @joei4cm

## 2.1.35

- **Wrap long lines** in the viewer's diffs and files, from the Wrap
  Lines button above them or Settings › General (`wrap-lines`), rather
  than scrolling them sideways. Thanks @Th1nkK1D
- Hovering a session in the sidebar shows a close button on it.
  Thanks @bigboss2063
- `window-padding-color` picks what the padding around a terminal's text
  shows: `background`, the terminal's background; `extend`, the default,
  the colors of the cells beside it, but for a row left at the
  background; or `extend-always`, theirs always, as in Ghostty.
- On a pane on a remote host, pasting a JPEG, GIF or WebP image uploads
  it to the host as a PNG already did, and a file dropped on the pane is
  uploaded too, rather than pasting this computer's path.
- On macOS, <kbd>⌥</kbd><kbd>←</kbd> and <kbd>⌥</kbd><kbd>→</kbd> move
  the shell's cursor by a word, as in Ghostty, rather than typing a `D`
  or a `C`.
- Updating Kero while an SSH bridge is connected no longer loses the
  saved sessions, and a session whose panes can't be restored is kept
  rather than dropped. Hosts get it with their next update.
- The Kero skill teaches agents when to run short commands themselves
  and to reuse the panes they already started.

## 2.3.35

- The Files tab's right-click menu drops its built-in
  **Open in VSCode** item: VS Code now plays by the same rule as every
  other app — tick it in Settings › General to pin it, untick it and
  it's gone.

## 2.3.34

- On macOS, Settings › General lists the computer's installed apps,
  live: tick one and the Files tab's right-click menu gains an
  **Open in <name>** item beside **Open in VSCode** — untick it, or
  uninstall it, and the item quietly drops off.

## 2.3.33

- **Keep computer awake** stops the computer from sleeping: **Always**,
  or **While agents work** in this computer's panes. Pick it in
  Settings › General, in the tray menu or from the command palette.
  Thanks @missuo
- Each session in the sidebar starts with the icon of the program it
  runs, and a split session shows how many panes it has: click the count
  to list them, each with its program, branch or folder, and status.
- **View › Toggle Dark Mode** (<kbd>⌘</kbd> <kbd>⇧</kbd> <kbd>L</kbd>)
  switches between the light and the dark appearance. Thanks @kgemici
- The Files tab's menu opens a file or folder in the app the system
  opens it with, including files the viewer can't show. Thanks @kgemici
- **Font features** in Settings › Terminal (`font-feature`) turns the
  font's OpenType features on or off, as Ghostty's does.
- OMP (oh-my-pi) is recognized as a coding agent, as Pi is. Thanks
  @frankberliner
- Dictation apps such as Typeless see the terminal as a text field, so
  they no longer leave their "copy this text" panel up after inserting.
  Thanks @missuo
- On macOS, with **Option is Meta** on, Option sends Alt to programs
  without also typing the key's special character or leaving a dead key
  to compose with the next letter. Thanks @iFwu
- On macOS 26, panes no longer exit with code 137 a second after they
  start, leaving them blank. Hosts on macOS get this with their next
  update. Thanks @gascs
- The browser's address bar opens a bracketed public IPv6 address
  instead of searching for it. Thanks @idealistichacker
- A second <kbd>⌘</kbd> <kbd>W</kbd> behind the viewer's save question
  no longer closes the pane beside it: the question keeps the keyboard,
  as the window's keys already do.
- A pane whose screen is still blank no longer quits the app just after
  it was created: reading an empty screen for assistive technology
  panicked, and the app went with it.
- Closing a remote connection no longer races with its read.
- kerod.log says why a restored pane came back as a shell (no agent
  session recorded, an unsupported agent, an invalid session ID, or
  agent resumption turned off), and notes when the previous kerod
  didn't exit cleanly.

## 2.3.32

- A right click on a row of the Files tab can copy its path: Copy Path
  puts the row's own absolute path on its host on the clipboard, and
  Copy Relative Path its path from the root the tree stands in, each
  with a toast to say it landed.

## 2.3.31

- `kero tui` fills the terminal with the session list, live: pick a
  session, or one of its panes, and you are in it, as `kero attach` —
  <kbd>Ctrl+B</kbd> <kbd>d</kbd> detaches to the shell, not back to
  the list. In the list, `n` starts a session, `s` splits a pane
  beside the row, `d` closes it, `r` renames, `/` filters, digits
  jump, and a tap or a click on a row enters it.
- Sidebar drags land where you drop them: a session dragged onto
  another group moves there, one dragged onto the sessions without a
  project moves back out of it, and a swap no longer voids the chain
  of pins below it. A move holds through the states the daemon
  broadcasts while it is on its way, until the daemon confirms it,
  refuses it, or it times out.

## 2.3.30

- <kbd>⌘</kbd> <kbd>W</kbd> with the keyboard in the viewer closes the
  viewer, asking first to save its edits, instead of the pane beside it.
  Opening a file, a diff or the branch's changes gives the viewer the
  keyboard.
- `kero ls --all` lists this machine's sessions and each host's, under
  the names `-H` takes, and says why a host is out of reach.
- On Windows, Codex's hook runs from every shell, including a Kero
  installed under a path with spaces. Thanks @f1sherb0y
- Filter list rules with `$~document` block every other kind of request
  instead of none. Thanks @kevin9327
- Kero keeps its agent skill and the Pi and OpenCode plugins current as
  it starts.

## 2.3.29

- Files opened from a host keep their cache in the system's own tmp,
  under `kero/cache`, which a reboot empties: the app's data folder no
  longer holds copies nothing ever cleaned. An open asks the host the
  file's size and holds its copy against it — one that matches serves
  as it is, one the host has changed since comes down again — and a
  copy left without its record, the tmp cleared around it, has the
  record rebuilt from its own content, so its edits still write back
  to the host.

## 2.3.28

- The Files tree stands where the pane works, not on its worktree's
  root: a `cd` within the pane moves the tree to the folder its shell
  lands in, and outside a git repository the tree follows the pane at
  last. What git tells the tree — the ignored faded, `.git` hidden —
  still runs off the worktree whole, and the Changes tab stays of the
  worktree as long as the pane works somewhere within it.
- **Reload**, beside the tree's root, reads every folder anew, open
  ones too: a change the tree did not watch — a file another program
  wrote, outside git or in — has its say once the tree reads again.

## 2.3.27

- `kero attach` enters a session from a phone's terminal over SSH: the
  first frame repaints it whole — scrollback, screen, cursor — and every
  frame after is the program's own bytes, so the terminal on the other
  end is the emulator: focus events and CSI u pass through untouched.
  <kbd>Ctrl+B</kbd> <kbd>d</kbd> leaves, as tmux's chord does, and a
  connection that drops reattaches by itself and repaints, never
  garbled. `kero new` grows `-s` as an alias of `-n`.
- The update mark beside a host in the sidebar shows only when asked
  for now, behind **Update hints** in Settings › Hosts — a host of a
  version the app cannot even talk to keeps its mark whatever the
  setting, as what it asks for is a fix. Beside the switch, **Update
  all hosts** brings every host behind this app up to it through the
  same install one host gets, each with its own turn.
- A pane that ran inside tmux comes back after a daemon restart with
  its tmux client, which holds the conversation it had — the agent's
  conversation resumes only when no client is there, no longer beside
  one.

## 2.3.26

- The Files tree has a **Preview** toggle above it, off by default: a
  click on a file only chooses it now, and the viewer keeps what it
  shows. With the toggle on, a click opens the file beside the panes as
  it did, and turning the toggle on opens the file chosen at once.
- <kbd>Space</kbd> previews the row chosen in the Files tree, or the
  file in the viewer with none chosen, on the Mac's Quick Look panel —
  which the tree's coming back had left without a row to look at.
- Making, renaming or deleting a file on a host with an older kerod
  tells of it, the toast saying to update the host, instead of the bare
  "unknown method" its kerod answers with.

## 2.3.25

- The right sidebar has a **Files** tab beside Changes: the pane's
  worktree, or its folder outside a git repository, with what git
  ignores faded and `.git` hidden, and a click opens the file beside
  the panes. **Toggle Files** (⌥⌘E) shows it.
- Files open in the viewer to edit, and <kbd>⌘</kbd> <kbd>S</kbd> saves
  them. A dot in place of the close button marks edits not saved yet,
  which closing the viewer or opening another file asks about first, as
  does saving a file that changed on disk since it was read. Unsaved
  edits and the files open in the viewer come back after a quit.
- **New File…** and **New Folder…** above the tree, and **Rename…** and
  **Delete…** in a file's or a folder's menu. A name with slashes makes
  the folders in it. Deleting asks first, and moves this machine's files
  to the Trash; a host has no trash, so its files go for good. Editing,
  making, renaming and deleting files needs the newer host, which comes
  with the app on this machine: hosts get it with their next update.
- Files and folders in the Files and Changes trees show their icons,
  and a changed file its letter at the right of its row.
- A file copied in Finder, or an image copied with its file, pastes as
  its path, as a drop of it sends, instead of nothing.
- In a window too narrow for the right sidebar beside the cards, the
  sidebar gets out of their way and comes back as you widen the window,
  and its button at the top right stays to show it when you want it. A
  viewer in a window that narrow shares the room with the panes instead
  of running under the sidebar, and on Linux the window's corner buttons
  stay in the corner as the sidebar comes and goes.
- The right sidebar's edge takes the pointer on either side of it, so
  it drags as it did not, and the viewer no longer keeps the last
  frame's width as the window resizes, shaking its edge and its text.
- The terminal's scroll bar looks as the lists' and the viewer's do: as
  wide, as faint, showing while the pointer is over the terminal rather
  than as it scrolls. The viewer's and the diffs' scroll bars take the
  lists' color too.
- Lines of a diff wider than the viewer come with a scroll bar at the
  bottom of the part of the diff in view, on each side of a split diff.

## 2.3.24

- Sessions come back whole after kerod restarts — an update, a reboot,
  a crash. A pane that had attached a tmux session attaches it again
  (Settings › General › **Re-attach tmux sessions after a restart**),
  and what a pane ran runs again, not only its shell.
- The restore waits for a kero to watch it: a headless daemon restart
  no longer re-attaches tmux sessions nobody is at, which would disturb
  the same session attached from elsewhere, as a phone. The moment a
  kero app connects, everything returns.

## 2.3.23

- The changes panel shows the changed files' tree beside their diffs, a
  button in its row of controls: a click on a file scrolls the diffs to
  it, one on a folder folds it, and the file whose diff is at the top
  shows as the one there. The button keeps the tree as you left it.
- **Collapse All**, beside it, folds every file's diff, keeping the file
  at the top there, and **Expand All**, in its place once all are
  folded, unfolds them.
- `scrollback-limit` now sets the scrollback the app's copy of a pane
  keeps too: before, it kept the terminal's default of 10 MB whatever
  the setting said, even 0.
- A quick tap in the settings sidebar is no longer missed.
## 2.1.34

- **Reorder projects** in the sidebar: drag a project's header up or
  down, or pick Move Up, Move Down, Move to Top or Move to Bottom in its
  menu. `kero projects move <project> <position|top|bottom|up|down>`
  does it from scripts, and the order stays across restarts.
- Teach Kero an agent it doesn't know, or fix the rules of one whose
  screen changed, in `agents.toml` beside the configuration file: an
  `[[agents]]` table each, with rules as herdr's manifests have them.
  `kero config check` reports an agent that is wrong, and the others
  still load. Hosts read it with their next update.
- **Session count** in Settings › General (`sidebar-session-count`)
  hides the number beside each project's name in the sidebar, for a
  sidebar that shows only what needs you. Thanks @Binaryify
- **Cell width** in Settings › Terminal (`cell-width`) widens or narrows
  the terminal's columns, from 0.8× to 2×, without changing the text's
  size or the rows' height: `1.03` adds a little space between
  characters, `0.95` takes a little away. Cells take whole pixels, so
  small steps can look uneven. Thanks @iFwu
- In shells that mark their prompts (OSC 133), such as fish,
  <kbd>⌥</kbd>/<kbd>Alt</kbd>-click on the prompt moves its cursor to
  the clicked spot.
- On macOS, CJK punctuation stays inside its cells: kerning is off
  unless **Font features** (`font-feature`) names `kern`.
- On Linux, Kero no longer draws its own minimize, maximize and close
  buttons where the desktop's title bars have none: under tiling
  compositors such as Hyprland and Sway, where the button layout
  (`gtk-decoration-layout`) is empty, as on i3, and under KWin on
  Wayland, whose title bar has its own. `KERO_WINDOW_CONTROLS=1` or `0`
  shows or hides them anyway.
- `kerod.log` says why a restored pane came back as a shell rather than
  its agent (no agent session recorded, an agent that can't resume, an
  invalid session ID, or resuming turned off), and notes when the
  previous kerod didn't exit cleanly. Hosts get it with their next
  update. Thanks @gezerui888

## 2.1.33

- **Keep computer awake** stops the computer from sleeping: **Always**,
  or **While agents work** in this computer's panes. Pick it in
  Settings › General, in the tray menu or from the command palette.
  Thanks @missuo
- Each session in the sidebar starts with the icon of the program it
  runs, and a split session shows how many panes it has: click the count
  to list them, each with its program, branch or folder, and status.
- **View › Toggle Dark Mode** (<kbd>⌘</kbd> <kbd>⇧</kbd> <kbd>L</kbd>)
  switches between the light and the dark appearance. Thanks @kgemici
- The Files tab's menu opens a file or folder in the app the system
  opens it with, including files the viewer can't show. Thanks @kgemici
- **Font features** in Settings › Terminal (`font-feature`) turns the
  font's OpenType features on or off, as Ghostty's does.
- OMP (oh-my-pi) is recognized as a coding agent, as Pi is. Thanks
  @frankberliner
- Dictation apps such as Typeless see the terminal as a text field, so
  they no longer leave their "copy this text" panel up after inserting.
  Thanks @missuo
- On macOS, with **Option is Meta** on, Option sends Alt to programs
  without also typing the key's special character or leaving a dead key
  to compose with the next letter. Thanks @iFwu
- On macOS 26, panes no longer exit with code 137 a second after they
  start, leaving them blank. Hosts on macOS get this with their next
  update. Thanks @gascs
- The browser's address bar opens a bracketed public IPv6 address
  instead of searching for it. Thanks @idealistichacker

## 2.1.32

- <kbd>⌘</kbd> <kbd>W</kbd> with the keyboard in the viewer closes the
  viewer, asking first to save its edits, instead of the pane beside it.
  Opening a file, a diff or the branch's changes gives the viewer the
  keyboard.
- `kero ls --all` lists this machine's sessions and each host's, under
  the names `-H` takes, and says why a host is out of reach.
- Kero keeps its agent skill and the Pi and OpenCode plugins current as
  it starts.
- On Windows, Codex's hook runs from every shell, including a Kero
  installed under a path with spaces. Thanks @f1sherb0y
- Filter list rules with `$~document` block every other kind of request
  instead of none. Thanks @kevin9327

## 2.1.31

- The terminal's scroll bar looks as the lists' and the viewer's do: as
  wide, as faint, showing while the pointer is over the terminal rather
  than as it scrolls. The viewer's and the diffs' scroll bars take the
  lists' color too.
- Lines of a diff wider than the viewer come with a scroll bar at the
  bottom of the part of the diff in view, on each side of a split diff.

## 2.1.30

- In a window too narrow for the right sidebar beside the cards, the
  sidebar gets out of their way and comes back as you widen the window,
  and its button at the top right stays to show it when you want it. A
  viewer in a window that narrow shares the room with the panes instead
  of running under the sidebar.
- The viewer kept the last frame's width as the window resized, shaking
  its edge and its text: it takes this frame's now.

## 2.1.29

- The right sidebar has a **Files** tab beside Changes: the pane's
  worktree, or its folder outside a git repository, with what git
  ignores faded and `.git` hidden, and a click opens the file beside
  the panes. **Toggle Files** (⌥⌘E) shows it.
- Files open in the viewer to edit, and <kbd>⌘</kbd> <kbd>S</kbd> saves
  them. A dot in place of the close button marks edits not saved yet,
  which closing the viewer or opening another file asks about first, as
  does saving a file that changed on disk since it was read. Unsaved
  edits and the files open in the viewer come back after a quit.
- **New File…** and **New Folder…** above the tree, and **Rename…** and
  **Delete…** in a file's or a folder's menu. A name with slashes makes
  the folders in it. Deleting asks first, and moves this machine's files
  to the Trash; a host has no trash, so its files go for good.
- Files and folders in the Files and Changes trees show their icons,
  and a changed file its letter at the right of its row.
- The file viewer's scroll bar shows only while the pointer is over the
  text or dragging it.
- A file copied in Finder, or an image copied with its file, pastes as
  its path, as a drop of it sends, instead of nothing.
- On Windows and Linux, the minimize, maximize and close buttons stay in
  the window's corner as the right sidebar comes and goes, instead of
  sliding off the window's edge with it.
- The right sidebar's edge takes the pointer on either side of it, so it
  drags as it did not. A window opened with the sidebar shown shows it
  at once, rather than sliding it in from nothing.
- Editing, making, renaming and deleting files needs the newer host,
  which comes with the app on this machine: hosts get it with their next
  update.

## 2.1.28

- The changes panel shows the changed files' tree beside their diffs, a
  button in its row of controls: a click on a file scrolls the diffs to
  it, one on a folder folds it, and the file whose diff is at the top
  shows as the one there. The button keeps the tree as you left it.
- **Collapse All**, beside it, folds every file's diff, keeping the file
  at the top there, and **Expand All**, in its place once all are
  folded, unfolds them.
- `scrollback-limit` now sets the scrollback the app's copy of a pane
  keeps too: before, it kept the terminal's default of 10 MB whatever
  the setting said, even 0.
- A quick tap in the settings sidebar is no longer missed.

## 2.3.22

- A tmux client names itself "tmux: client" once it attaches, and the
  pane's foreground check knows the form now: the detection 2.3.21
  brought kept working only until the client attached.

## 2.3.21

- Claude Code running inside tmux is seen now: a pane whose foreground
  is a tmux client takes the agent from the tmux session's own panes,
  so the sidebar's status, the Needs-you notifications and the changes
  panel work there as they do in any other pane.
- Claude Code's hooks report to kerod over its socket, attributed
  through tmux's topology when the pane sits behind its client. kerod
  installs them into Claude Code's settings itself — additively,
  idempotently, touching nothing of the user's own — and stays silent
  when kero is broken, so Claude Code never notices. Settings › Hosts
  and a host's menu carry the hooks' Install and Uninstall.

## 2.3.20

- The Files view's tree has a **Reload** button, beside the Preview
  one: a folder's listing sits as it came, and what changed on the
  machine since — a file added, a folder gone — shows once it reads
  the tree anew. It works for the local machine's folders and a remote
  host's alike.

## 2.3.19

- **Smart details**, under Settings › Git, takes a session's detailed
  row down to one line: its branch in a repository, else its folder
  (`sidebar-smart` in the configuration). While it is on, the branch
  and folder switches stand off, greyed out beside it.

## 2.3.18

- A session's detailed row in the sidebar shows its branch and its
  folder on a line each, and each line its own setting: **Show branch
  in sidebar** and the new **Show folder in sidebar**, side by side
  under Settings › Git (`sidebar-path` in the configuration). Both off,
  the row keeps its name alone; a session outside a repository shows
  its folder, where its branch line has nothing to say.

## 2.3.17

- "Show branch in sidebar" reaches the sidebar's detailed rows: their
  second line showed the branch and its changes whatever the switch
  said, so it read as broken. Turned off, the line falls to the
  session's status message, else its folder.

## 2.3.16

- A theme colors the whole window now, as it does in Ghostty: the panes,
  their text, the accent and the terminals' colors, over its wash,
  instead of only the wash under the cards. Settings › Appearance ›
  **Theme** shows a row of light themes and a row of dark ones, each
  drawn in its own colors: a click picks one for the windows of that
  appearance, and `light:paper,dark:dusk` sets both in the
  configuration.
- New themes: **Paper**, white panes in ink on a flat gray, and
  **Tide**, **Apricot**, **Aurora** and **Dune**. The dark themes no
  longer look alike: each has a hue of its own.
- Each theme tints the programs' colors to its hue, so that they sit
  with the theme rather than look the same in every one.
- In the light, a pane lies flat on the theme with a hairline instead of
  a shadow.
- A Ghostty theme, one of Kero's or your own in ~/.config/ghostty/themes,
  still colors the window, its panes and terminals: Settings ›
  Appearance › **Ghostty themes** picks one for light windows and one
  for dark, in place of the theme above, and Terminal has no Colors
  group anymore. `theme` in the configuration is the window's theme,
  and `background` still picks Kero's theme where it is `kero`.
- Paper is the theme a window starts with, and `theme` names Kero's
  themes as the tiles under Settings › Appearance › **Theme** do:
  `paper`, `petal`, `mist`, `meadow`, `dusk`, `tide`, `apricot`,
  `aurora`, `dune` or `plain`, a Ghostty theme, or one for each
  appearance, as `light:paper,dark:dusk`. **None** under Settings ›
  Appearance › **Ghostty themes** goes back to it, Paper until you
  choose another of Kero's.
- `background` is gone: a `background = petal` line still picks that
  theme, and `theme = kero` still follows it, while saving from Settings
  writes `theme` in its place.

## 2.3.15

- A session's row in the sidebar can stand on two lines: the message its
  program reported, as with `kero report`, else its branch and its
  changes, else its folder. A long branch no longer gets cut to a few
  characters by the name. Settings › General › **Sidebar rows** keeps
  the one-line rows as **Compact**, and `sidebar-rows` sets it in the
  configuration; the rows keep their density setting, which says how
  tall and large they stand.
- Settings › Terminal › **Scrolling** sets how far a notch of the mouse
  wheel scrolls, and how fast scrolling with two fingers goes, as
  Ghostty's `mouse-scroll-multiplier` does in the configuration.
- A configuration that is a symlink, as one kept in a dotfiles
  repository, stays a symlink when you save from Settings, and an edit
  to the file it points to applies at once.
- `kero report` works when a program runs it with no terminal, as
  Claude Code's shell tool does: the report reaches the pane's row all
  the same. Hosts get it with their next update.

## 2.3.14

- The Files view of a remote host gains Download and Upload in its
  right-click menu: a file or folder downloads to this machine through
  a save dialog — a folder arrives with its insides whole — and picked
  files upload into the folder, named to keep clear of what already
  sits there.
- A transfer travels over the connection's own stream — files of any
  size — shows its progress in the Files view and the panel's header,
  and can be cancelled mid-flight; a host still on an older kero asks
  for its update first.

## 2.3.13

- A project's header dragged onto another host's moves its host's whole
  section of the sidebar there, and the order stays: before, the drag
  was refused in silence, which read as a broken one.

## 2.3.12

- “Show branch in sidebar” saves: the setting's key was missing from
  the configuration's table, so a restart brought the branch back.

## 2.3.11

- A theme picked under Settings › Terminal stands the terminal on its own
  background, as Ghostty does; before, only the built-in Kero theme read
  right, and every other theme's colors sat on the card's color instead.

## 2.3.10

- A file of the Files view drags to other apps and folders: this
  machine's as itself, a remote host's as the copy Kero fetched of it.
- The Files view's right-click menu gains Copy and Paste of a file —
  past it crosses hosts — and Delete of a file or folder, which asks
  first and refreshes the folder.

## 2.3.9

- Settings › Git gains “Show branch in sidebar”, off by itself without
  touching the panes' branch or the changes panel; it sleeps while
  “Show git status” is off.

## 2.3.8

- Session rows show no up-and-down arrows while hovered: a drag moves
  a session, and the rows keep their view clear.

## 2.3.7

- The standard sidebar density stands a project's sessions in the
  colored block with its bar at the edge, as the compact one does; the
  densities differ in their spacing alone now.

## 2.3.6

- The Files view's Preview starts off, and turning it shows the chosen
  file at once, hides what showed at once.
- Turning “Show git status” off hides the branch beside a session's
  name for remote hosts' projects too, not only the local one's.

## 2.3.5

- Updating Kero on a host restarts its kerod when the update lands, so
  the new version is the one that answers, not only the one on disk;
  the install's confirmation says so now too.

## 2.3.4

- Updating Kero on a host installs through the app's own download,
  instead of asking the Kero there to update itself: one another build
  installed reaches for that build's releases, where this fork's
  versions never are.

## 2.3.3

- Installing on a host keeps trying a download the route cuts, instead
  of stopping at the first broken read.

## 2.3.2

- The sidebar groups by project only: the flat and by-date views are
  gone, and the sidebar's sort button now picks the order of a
  project's sessions and nothing else.
- A host the app cannot reach offers Reinstall Kero… in its menu, for
  the machines whose Kero was installed by another build and so never
  hear of updates. Its note carries a Remove beside the retry.
- A session's row keeps its name clear of the highlight that picks it.
- Settings' "Open files" has two choices: the system's default app, or
  a file pane.

## 2.3.1

- The Files view's open chips are one Preview toggle now. A click on a
  file selects it — one selection for the tree and Space's Quick Look,
  always — and shows its preview under the tree only while the toggle is
  on. Double-click opens a file the way Settings' "Open files" picks:
  the system's default app, a file pane, or the host's editor.
- Open With's Choose App lists every installed app, not only those that
  claim the file's type.
- Opening a file in the editor no longer leaves a pane showing exec's
  error when the editor names a missing CLI: VSCode opens it instead.
- Installing Kero on a host goes through the machine you sit at: it
  downloads what the host needs, carries it over the connection, and
  installs offline — for hosts that cannot reach GitHub. Installs and
  updates now come from this fork's releases.

## 2.3.0

- The sidebar's sessions can be reordered: drag a session anywhere, or use
  the arrows a selected or hovered row shows. A session you move stays
  glued behind the one you dropped it on, following it while new sessions
  still sort themselves in; dragging into another project's group moves
  it there. "Reset to Auto Order" in a session's context menu puts it
  back. The sidebar's sort button still picks Created or Updated for the
  sessions you leave alone.
- The sidebar has a compact tree look by default: tighter rows, and each
  group's sessions drawn as a block with its project color on the left.
  Settings' "Sidebar density" switches back to the standard size.
- A Files view joins Changes in the side panel (⌘⇧F, Ctrl+Alt+F).
  Double-click a file to open it the way the view's picker chooses —
  Preview, a File Pane, or the Host's Editor — Space Quick Looks it, and
  the context menu opens it with the system's default app, in VSCode,
  or with any installed app you pick.
- Files on a remote host's sessions download to a local cache when
  opened, and edits from any editor sync back a second after they
  settle, checked against what was read so nothing is overwritten
  silently. Hosts pick this up with their next update.
- The pane header's controls gain a side panel toggle, at the split
  buttons' left.

## 2.2.0

- Clicking a coding agent in Vibe Island's notch panel jumps to its
  session and pane in Kero, with the window in front. Set it up under
  Settings › Agents (**Vibe Island**): the button writes the jump rule
  Vibe Island needs (1.0.22 or newer, restarted after a change).
  Without the rule, Vibe Island only raises Kero's window. Kero answers
  `kero://focus` URLs, matching the agent's session, its pane's
  terminal, or its working directory, in that order.

## 2.1.24

- On macOS, dragging Kero's window by its top no longer makes it
  shake.

## 2.1.23

- On macOS, Kero keeps its place in the Dock after it updates itself.

## 2.1.22

- With no session open, Split Right (⌘D) starts one. Thanks @iamvicliu
- Images a program like Pi showed no longer stay over the screen once
  it clears it, as with Pi's `/new`. Thanks @jorben for the report
- After Kero relaunches to use a newer kerod, quitting it quits it
  instead of leaving it stuck open.

## 2.1.21

- In a narrow sidebar, a session's time, and its ⌘ number while you
  hold ⌘, show whole beside a long name, which ends in an ellipsis
  instead. Thanks @jamdaniels for the report

## 2.1.20

- A quick terminal drops down from the top of the screen over any app
  and goes back up when you press its shortcut again. Give it a
  shortcut in Settings › Keyboard (**Quick Terminal**); **View › Quick
  Terminal** and the menu bar icon open it too. Its session keeps
  running while it's hidden.
- On Windows, an agent finishing in the session you have selected
  shows its notification while another app is in front. Thanks @Maasea
  for the report
- Return presses a confirmation's action, such as Close Pane, as its
  ↩ says. Thanks @iamvicliu
- On a Mac, after Kero updates itself, quitting an app you started in
  a pane no longer ends every pane's shell.

## 2.1.19

- **Session › New Session in Worktree…** (⌘⌥T) starts a session on a
  new branch in a git worktree of its own, so agents working side by
  side don't trip over each other's changes. Closing the session offers
  to remove the worktree. `kero new --worktree <branch>` does the same
  from the command line.
- Kero remembers the conversations of Claude Code, Codex, Pi and
  OpenCode that ran in its panes, so you can resume one after its
  session is closed: ⌘P lists recent ones, and **Session › Resume
  Conversation…** (⌘⇧O) lists them all. Turn on Settings › General ›
  **Session history** to list them at the bottom of the sidebar too,
  under **Ended** and **Archived**. `kero history` and `kero resume` do
  the same from the command line. Thanks @ak4duy
- Drop folders onto the sidebar to open them as projects. Thanks
  @p1xelll
- Dragging the sidebar's empty space moves the window, as the top bar
  does. Thanks @jamdaniels for the request

## 2.1.18

- On a Mac, programs run in Kero can use the microphone and the camera,
  and control other apps: macOS asks first, as it does for other
  terminals. Thanks @jamdaniels for the report
- Kero reaches SSH hosts with the SSH agent your shell sets up, such as
  1Password's, as `ssh` in a terminal does. Thanks @frankittee for the
  report
- **Close All Sessions** in a project's menu ends every session in the
  project and keeps the project. Thanks @netube99
- Pressing Command while a trackpad scroll is still coasting no longer
  changes the font size. Thanks @iamvicliu

## 2.1.17

- Codex 0.164's panes resume their own conversations after kerod
  restarts, now that one Codex app server runs every pane's hooks. On
  another machine, this works once that host gets this update. Thanks
  @voidyuu for the report
- `kero browser snapshot` prints what a page shows as roles and names,
  each element with a ref that `click`, `type` and the rest take with
  `--ref`. `kero browser screenshot` works on a pane not on screen, and
  `kero browser cookies save` and `load` keep a browser's sign-ins, as
  Playwright's storage state or a `cookies.txt`.
- With Kero's icon showing, Command+W and the close button close the
  main window rather than hide it, and Kero keeps running in the menu
  bar or the notification area.
- macOS 27 no longer runs an AutoFill helper process for Kero.

## 2.1.16

- **Settings › General › Show app icon** on a Mac puts Kero in the Dock
  and the menu bar, the Dock only, or the menu bar only. Windows and
  Linux always show it in the notification area. Its menu opens Kero
  and Settings and checks for updates. While the icon shows, closing
  the window keeps Kero running there.
- `kero events` prints what happens to sessions and panes as it
  happens, such as a pane coming to need you, so a script can follow
  every agent without polling `kero status`. On another machine, it
  works once that host gets this update.
- macOS no longer runs an AutoFill helper process for Kero.

## 2.1.15

- yazi's image previews show the image, not a box of placeholder
  characters, locally and over SSH. Thanks @voidyuu for the report

## 2.1.14

- On a Mac, Command+Left and Command+Right go to the start and end of
  the line in the shell, as in Ghostty. Thanks @eliottwantz
- Kero speaks Japanese: pick it under **Language** in Settings.
- Powerline's rounded separators in prompts fill the line's height,
  with no gap when the line height is above 1.
- On Linux, closing Settings no longer closes the app.

## 2.1.13

- Mouse clicks and drags work in herdr and other apps built on
  crossterm, locally and over SSH.
- Programs that change what Backspace or Alt sends, or how the keypad
  works with NumLock, get the keys as they asked for them.

## 2.1.12

- Pasting an image alone, such as a screenshot, into a pane pastes the
  path of a file with it, which agents like Claude Code attach as an
  image. Before, it pasted nothing. Thanks @jorben
- **Settings › Terminal › Font** lists every monospaced font you have
  installed, such as Nerd Font builds, not only the common ones.
  Thanks @smallnest
- The Changes panel no longer closes the app when it shows Python code
  with a single-quoted f-string, such as `f'{x}'`.

## 2.1.11

- You can drag the terminal's scroll bar. It shows when you scroll or
  point at the right edge of a pane, even at the bottom, widens under
  the pointer, and fades out a second after you stop.
- In panes on Windows, Ctrl+C ends programs such as `vite` or
  `ping -t`. Windows hosts get it with their next update.

## 2.1.10

- On Windows, pasting with Ctrl+V into a text field, such as a host's
  address in **Settings › Hosts**, pastes once, not twice.

## 2.1.9

- On a Mac, Command+Backspace clears the line you're typing in the
  shell, as in Ghostty. Thanks @eliottwantz

## 2.1.8

- With the Tailscale app on a Mac, **Settings › Hosts › Let other
  machines connect** no longer says Tailscale isn't running when it is,
  and kerod listens on your tailnet as it should.

## 2.1.7

- Kero can update a host that runs the Kero desktop app, not only the
  server build: turn on **Settings › Hosts › Let them update Kero here**
  on that computer (`remote-updates = true`), and its project in your
  sidebar shows **Update** when it's behind. The app there updates,
  relaunches and restarts kerod. It's off unless you turn it on, and the
  host needs 2.1.7 itself, so update it there once more first.

## 2.1.6

- A session open in Kero on two machines no longer takes the size of a
  machine you've walked away from: Kero sizes it for the one you're at,
  and gives it back to the other as soon as you return there or this one
  quits or sleeps. Hosts get it with their next update.
- Panes and sessions on a Windows host are named by their folder
  (`mygo`), not its whole path (`C:\Users\you\dev\mygo`).

## 2.1.5

- A session open in Kero on two machines takes the size of the one you're
  using, the one you last typed, scrolled or switched to the session in,
  rather than of the last to resize it. Resizing a split on one machine
  no longer cuts off the bottom of the pane on the other. Hosts get it
  with their next update.
- Dragging the divider between panes, or the sidebar's edge, leaves the
  keyboard in the pane you were typing in.
- After an update, Kero offers to restart kerod only when the update
  changed it.

## 2.1.4

- The folder picker and the command palette scroll with the mouse wheel
  and trackpad, rather than snapping back to the highlighted row. Thanks
  @ak4duy.

## 2.1.3

- On Windows, turning on **Let other machines connect** in Settings ›
  Hosts no longer flashes a console window open, nor does Kero on
  another machine connecting to it.
- Settings › Hosts leaves the commands for setting up a host to the guide
  it links to.

## 2.1.2

- Settings › Hosts can share this computer with Kero on your other
  machines: turn on **Let other machines connect**, and copy the address
  it shows to add it there. kerod then listens on your tailnet, and only
  your Tailscale account may connect. kerod now follows `listen` and
  `listen-allow` in the config file as they change, without a restart,
  and a listener turned off drops the connections it took.
- Hosts can be edited in Settings › Hosts: a host renamed keeps its
  connection and sessions, and one given another address connects again.
  The page links to the guide to setting up hosts.
- On Windows, a restored pane's shell starts under its history, rather
  than drawing what you type at the top of the pane.

## 2.1.1

- On Windows, the mouse wheel scrolls full-screen programs that take the
  mouse as they start, such as pi, rather than stepping through their
  prompt history. Kero now runs panes in the newer console Windows
  Terminal uses, which it ships, so programs get the mouse, the wheel and
  what they draw as they would there. Windows hosts get it with their
  next update.

## 2.1.0

- Browser panes show web pages beside your terminals: the dev server an
  agent works on, the docs it reads, the pull request it opened. One
  splits, zooms, moves and closes like any pane, and comes back on the
  same page when Kero restarts. Open one with <kbd>⌘</kbd> <kbd>⇧</kbd>
  <kbd>B</kbd>, by typing an address in the command palette, or with
  `kero split --url localhost:3000`; <kbd>⌘</kbd> <kbd>L</kbd> goes to
  its address bar, which shows the site's icon.
- `kero browser` drives a browser pane's page the way `kero send` and
  `kero read` drive a terminal: it opens pages, clicks, types, waits for
  elements or text, reads the page's text and HTML, runs JavaScript and
  takes screenshots. Like `kero do`, it needs Remote Control.
- Browser panes block ads and trackers, with EasyList and EasyPrivacy to
  begin with. Settings › Browser turns it off or picks other filter
  lists, or `browser-block-ads` and `browser-filter-list` in the config
  file, which takes the URL of any list in Adblock Plus syntax too.
- With `focus-follows-mouse`, the pane the pointer moves into gets the
  focus.
- Dim unfocused terminals, in Settings › Terminal, or
  `dim-unfocused-terminals = false`, keeps the terminals you're not in
  from fading.
- The command palette finds commands and Settings pages by keywords, and
  by their English names in any language.
- Kero shows sessions that run on other machines, such as a Linux dev box,
  a cloud VM or a WSL distribution, in the same sidebar, tagged with each
  host's name, with their statuses and notifications. Add a host in
  Settings › Hosts by the address you'd give ssh, `me@devbox`: Kero
  reaches it over
  SSH with your keys and agent, or through kerod's listener on your
  tailnet (`listen = tailnet://:7373`), which Tailscale tells who
  connects to. One compressed connection carries all of a host's panes,
  and a host whose link drops shows its sessions faded until Kero
  reconnects on its own.
- On a host, New Session, Open Project (which lists the host's folders),
  Command-clicking a path (which opens it in the host's `$EDITOR`) and
  pasting an image or files (which copies them to the host) all act on
  the host. Its programs drive the app with `kero focus` and `kero do`
  only once you turn on its Remote Control.
- The sidebar stays flat with hosts: their projects follow yours, each
  tagged with its host's name, so the same repository on two machines
  sits side by side. A host has a row of its own only when it needs you,
  as when it can't be reached; one with no sessions doesn't show. Its
  menu is in its projects'. Each host wears a color, picked from its name or set
  with `color=`, on its tag and its name in a pane's header. With hosts,
  Open Project lists any machine's folders in Kero, with a switch
  between them.
- The server build of Kero runs kerod and the CLI on Linux, macOS and
  Windows with no app, display or GTK: `curl -fsSL
  https://github.com/egoist/kero/releases/latest/download/install-server.sh
  | sh`, or on Windows `irm .../install-server.ps1 | iex`. The app offers
  to install it on a host that has no Kero, and to update it to the app's
  version, signed as the app's updates are. Windows hosts are reached
  over OpenSSH, whose shell may be cmd or PowerShell.
- `kero -H <host>` and `$KERO_HOST` run commands on a host's sessions; `kero
  hosts` adds, checks and installs hosts; `kero clients` lists who is
  connected to kerod; `kero daemon install-service` runs kerod as a
  systemd user service, a launchd agent or a Task Scheduler task, and
  `kero daemon serve` in the foreground.
- kerod's socket is its user's from the moment it is made, and kerod
  refuses connections of other users' processes. The login shell is
  looked up through NSS, so LDAP and SSSD accounts get theirs.

## 2.0.11

- The changes panel no longer jumps to the bottom of the list the first
  time a long file's diff scrolls into view, and the header of the file at
  the top of the list stays there as a file is folded, rather than
  vanishing for a moment. Only the diffs in view are built, so a long list
  of changes scrolls as quickly as a short one.
- On Windows 11 24H2 and later, clearing a pane clears the console's screen
  too, so PowerShell's inline predictions no longer draw on the line the
  prompt was on before.

## 2.0.10

- Each pane's title shows the branch it works on and the lines its changes
  add and remove since the last commit, `fix-login +40 −2`, and a merge or
  rebase in progress; click it to open the changes panel. A session on a
  branch other than the repository's default shows that branch in the
  sidebar, and its tooltip how far it is ahead of or behind its upstream
  and how many files changed.
- The changes panel (Option-Command-G, Ctrl+Shift+G on Windows and Linux)
  lists the files a session changed since its agent's last turn, since the
  last commit, or since the branch left the default one, each with its diff
  below it, which follows the file as it changes. Fold a file, resize the
  panel, switch between unified and side-by-side diffs, and in Last Turn
  revert a change or mark it kept.
- `kero diff` prints a pane's changes as `git diff` does, untracked files
  included; `--turn` and `--branch` choose what to compare against. `kero
  status --json` and `kero ls --json` include each pane's branch and
  changes.
- Sessions in a worktree outside its repository join the repository's
  project instead of starting one of their own.
- `git-status = false` stops Kero running git in your repositories, and
  `diff-layout` keeps the changes panel's diffs unified or side by side.

## 2.0.9

- Only agents that show their work with a progress bar, as Kiro and
  Qwen, turn their pane working by it: Neovim's language-server progress
  no longer marks its pane as working.

## 2.0.8

- Agents no longer rename the session they start in: an unnamed session
  keeps showing its agent's own title, as "Duplicate spinner in pane
  header", not a name in words joined by dashes.
- Files dropped on a pane paste their paths quoted for the program's
  shell, newlines and PowerShell's included.
- Find in a pane highlights a match that wraps in from above the view.
- A pane's scrollback stays whole as it reaches its limit, and a restored
  pane keeps the blank rows at the bottom of its screen.

## 2.0.7

- A split pane's title leads with its program's logo: Claude Code's,
  Codex's and other agents', Node.js's for a script node runs, as vite,
  and those of bun, deno, python, vim, git and docker; a shell's is a
  bolder terminal icon.
- A split pane shows its status once, by its title, not again in the
  chip beside it.
- An unnamed session takes its name from the program in the pane you're
  in, else in the one that most needs you; `session-name` chooses
  between these and the first pane's folder.
- Clear Scrollback in a pane's context menu clears as Cmd+K does, the
  screen too, and works on a full-screen program's.

## 2.0.6

- Images programs show appear in their panes, as grok's preview of a
  pasted image, through the Kitty graphics protocol, as in Ghostty.
- Command-hovering an image's path in a pane previews the image.
- Files dropped on a pane paste their paths, escaped for the shell, as in
  Ghostty: an agent takes a dropped image as a file it attaches.
- The mouse lands where it points in programs that take it in pixels:
  Claude Code's "Jump to bottom" lights up and takes a click, and dragging
  selects its text again.
- Programs asking the terminal's colors get the theme's: Copilot CLI's
  input box is light on a light theme. Colors a program sets for the
  terminal show, and programs that follow the appearance, as Claude Code
  and Copilot CLI, change with it when it goes from light to dark.
- Box drawing and blocks keep their colors under `minimum-contrast`, and
  only rows a program fills extend into a pane's padding, as in Ghostty:
  Copilot CLI's input box and tabs draw as they should.
- A name an agent gave its session with `kero rename` goes when a new
  conversation starts in the session's first pane.
- After updating, Kero asks to restart kerod, whose sessions restore as
  after a restart of the Mac.

## 2.0.5

- Find in a pane's scrollback with Cmd+F (Ctrl+F on Windows).
- Text stays readable on a light background: colors meant for a dark one,
  as Claude Code's near-white grays, get enough contrast with it. The new
  `minimum-contrast` setting sets how much, as in Ghostty.
- Command-hovering a link in a terminal underlines it.
- A pane shows where its agent works: the worktree Claude Code went into,
  rather than the folder its shell started in. Links, Copy Directory and
  Reveal follow it.
- Codex sessions are told to the pane that runs them, for resuming after
  kerod restarts, rather than to the pane that first started Codex's
  background service.

## 2.0.4

- Terminals show the cursor chosen in Settings, its shape and whether it
  blinks, rather than always a blinking block.

## 2.0.3

- An agent sitting at its prompt no longer shows as needing you, as Claude
  Code did a while after answering. A bell or a program's desktop
  notification leaves its status alone; programs' notifications show as
  they are.

## 2.0.2

- Installing the command line tool on macOS asks for an administrator's
  password instead of failing.

## 2.0.1

- Kero speaks Simplified Chinese; pick the language in Settings.
- Rename a project from its menu in the sidebar.
- `kero skill setup` hooks Claude Code, Codex, Pi and OpenCode into Kero as
  they start: an agent learns its session and pane, names an unnamed session
  after its task, and resumes when kerod restarts.
- `kero new|split --wait` and `kero wait --exit` exit with the command's
  status.
- When kerod runs another version of Kero, a Restart Service chip offers to
  restart it. Settings shows updates on its General page.
- A home directory pane shows `~` once in its header.

## 2.0.0

Kero, rewritten from the ground up: sessions grouped by project in a sidebar
that shows which are working, which need you and which are done. Sessions run
in kerod, a daemon of their own, so quitting Kero leaves them running.

- Runs on macOS, Windows and Linux.
- The `kero` CLI drives sessions from a shell or an agent.
- Updates itself from Kero's releases.
