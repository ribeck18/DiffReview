# The Project

this will be a review tool i can use to review the work that ai agents do. 
It will allow me to jump through what the agent did, either file by file or func by func. 
I want to be able to follow in a logical way so if a func relies on something else, i need to be able to see that something else.
I want to then be able to mark each section I go through as reviewed. 
When I review I want to be able to make notes attached to specific files or funcs that I am looking at. When I finish it should give me a report of my notes and the associated files/lines so that i can plug that back to an AI agent.

# AI Usage
While this is a tool for AI Agents, I want to write all of this by hand. My real goal here is to improve my skill as a software engineer and computer scientist. I want to still build a tool that i will actually use tho and this is something I can really use.
However, I am using AI to help me learn, answer questions, and plan. It is never allowed to show me code or do the real thinking for me.

# MileStones

## Phase 1: The Working Skeleton (Week 1 — v1.0)
**Goal:** A single Go binary that reads `git diff` and lets you page through changed files.

- [ ] **Milestone 1.1:** Run `git diff` via `os/exec` and capture the raw output.
- [ ] **Milestone 1.2:** Parse the raw output into a `[]FileDiff` slice (filename + raw diff lines).
- [ ] **Milestone 1.3:** Print one file at a time with basic ANSI colors (`+` in green, `-` in red, `@@` hunk headers in cyan).
- [ ] **Milestone 1.4:** Add simple keyboard controls (`n` next file, `p` previous file, `q` quit).

---

## Phase 2: Real TUI & Hunk Navigation (Weeks 2–3 — v1.5)
**Goal:** Turn it into a smooth, full-screen terminal app.

- [ ] **Milestone 2.1:** Migrate the UI to **Bubble Tea** (`charmbracelet/bubbletea`) for clean full-screen rendering and arrow-key/`j`/`k` scrolling.
- [ ] **Milestone 2.2:** Parse each file into individual **Hunks** (`@@ ... @@`), not just whole files.
- [ ] **Milestone 2.3:** Add a split or top/bottom layout: a **file list sidebar** on the left showing progress, and the **diff viewer** on the right.
- [ ] **Milestone 2.4:** Add a **Mark as Reviewed** toggle (`r` or `space`) that checks off files/hunks as you go.

---

## Phase 3: AI-Review Workflow Features (Weeks 4–5 — v2.0)
**Goal:** Make it genuinely better than `git diff` for reviewing AI-generated code.

- [ ] **Milestone 3.1:** Support reviewing **staged** (`--cached`), **unstaged**, or **branch vs. main** (`git diff main...HEAD`) via CLI flags.
- [ ] **Milestone 3.2:** Add **inline comments/notes**—press `c` on a hunk to attach a quick note (e.g., *"fix error handling here"*), saved to a local `.diffreview.json` or exported to Markdown so you can paste it back to an AI agent.
- [ ] **Milestone 3.3:** Add **syntax highlighting** for the actual code inside the diff (using `chroma`).
- [ ] **Milestone 3.4:** Add **jump-to-editor** (`e` key) to open the current file at that exact line number in Neovim (`nvim +<line> <file>`).

---

## Phase 4: Polish & Speed (Optional — v3.0)
**Goal:** Make it feel like a pro-grade dev tool.

- [ ] **Milestone 4.1:** **Side-by-side diff view** toggle (old vs. new columns).
- [ ] **Milestone 4.2:** **Search/filter** (`/` key) to jump to a file or search for a symbol across all diffs.
- [ ] **Milestone 4.3:** **Watch mode**—auto-refresh when files change on disk while an AI agent is actively editing.
- [ ] **Milestone 4.4:** Package & install it globally (`go install`) so you can run `diffreader` in any repo.

