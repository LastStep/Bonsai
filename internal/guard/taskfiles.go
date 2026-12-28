package guard

// An agent's shell writes that could change a task file, or Bonsai's own files, under a name the line does not spell
// out: a folder copied from above, a glob, a link to a file, and git putting back another commit's copy.

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
)

func (r *delRun) landings(x delExec, ts []writeTarget) []writeTarget {
	var all []writeTarget
	for _, t := range ts {
		srcs := delLiterals(t.srcs, x)
		if t.copies && !t.tree {
			for _, src := range srcs {
				for _, dir := range r.dirsFor(x.dirs, src.text) {
					t.tree = t.tree || !src.expand && src.text != "" && !src.glob && delFolder(dir, src.text)
				}
			}
		}
		if !t.destDir {
			all = append(all, t)
			continue
		}
		whole := t
		whole.tree = false
		for _, src := range srcs {
			if src.expand || src.text == "" {
				continue
			}
			if names := r.heldNames(x, src); t.copies && !t.parents && len(names) > 0 {
				for _, name := range names {
					in := t
					in.op.text = strings.TrimRight(t.op.text, `/\`) + "/" + name
					all = append(all, in)
				}
				continue
			}
			base := delBase(src.text)
			if t.parents {
				base = strings.TrimLeft(path.Clean(src.text), "/")
			}
			if base == "" || base == "." {
				whole.tree = t.tree // cp -r x/. d puts what x holds straight into d
				continue
			}
			in := t
			in.op.text = strings.TrimRight(t.op.text, `/\`) + "/" + base
			in.op.glob = t.op.glob || src.glob
			if t.moved && src.glob {
				in.tree = false // a move onto a folder that holds anything fails, but for mv -b: mv dist/* . passes
			}
			all = append(all, in)
		}
		all = append(all, whole)
	}
	return all
}

// maxHeld bounds the names judged one by one, for the guard's time.
const maxHeld = 500

// A copy of x/* or x/. into the project's top would else be judged by all the names it might bring, and every such copy
// refused. None, so judged that way, for all but a plain copy that opens its line: anything run before it could have
// changed the folder, what the folder holds, or what the words mean. link/.. is out too: the system takes it from the
// link's target.
func (r *delRun) heldNames(x delExec, src delOp) []string {
	text := src.text
	if x.d != shBash {
		text = strings.ReplaceAll(text, `\`, "/")
	}
	folder, last := path.Split(text)
	if last == "." {
		last = "*"
	} else if !src.glob || strings.ContainsAny(last, "([") {
		return nil
	}
	if !r.opens || strings.ContainsAny(folder, "*?[(~") || strings.Contains(folder, "..") {
		return nil
	}
	items, err := os.ReadDir(delAbs(r.base, folder))
	if err != nil || len(items) > maxHeld {
		return nil
	}
	var names []string
	for _, item := range items {
		if ok, err := path.Match(strings.ToLower(last), strings.ToLower(item.Name())); err != nil || ok {
			names = append(names, item.Name())
		}
	}
	return names
}

// A substitution in the command runs before it: its own list, walked first, clears delRun.opens.
func opensLine(l *shList, k int) bool {
	c := &l.cmds[k]
	return k == 0 && l.depth == 0 && len(c.words) > 0 && c.op != "|" && c.op != "&" &&
		listHas([]string{"cp", "copy-item"}, strings.ToLower(c.words[0].text))
}

// A later write through a link would go unread: a hard link has no trace of its target, and the check reads a symbolic
// one only while its own name is written out. A relative symbolic target is read from the link's folder.
func linkSources(word string, srcs, dests []delOp, hard, tree bool) []writeTarget {
	var out []writeTarget
	add := func(op delOp) {
		out = append(out, writeTarget{op: op, word: word, link: true, tree: tree, taskOnly: !hard})
	}
	for _, src := range srcs {
		add(src)
		if hard || src.expand || delIsAbs(src.text) || strings.HasPrefix(src.text, "~") {
			continue
		}
		for _, dest := range dests {
			for _, folder := range []string{dest.text, path.Dir(dest.text)} {
				if !dest.expand {
					in := src
					in.text = folder + "/" + src.text
					add(in)
				}
			}
		}
	}
	return out
}

// mayWrite reads one path; a glob or a folder copy may land on Bonsai's own files by many.
func (s *shellRole) ownReach(dir, p string, t writeTarget, glob, dots bool) Decision {
	j := s.rr.j
	forms, err := pathForms(dir, dir, p)
	if err != nil {
		return allow(RuleShell, "")
	}
	own := append([]string(nil), s.bonsaiOwn()...)
	if j.session != nil {
		own = append(own, bonsaiOwnIn(j.session.root)...)
	}
	fold := caseInsensitive(s.rr.main)
	for _, abs := range forms {
		for _, o := range own {
			if !mayReach(abs, o, t.tree, glob, fold, dots) {
				continue
			}
			d := deny(RuleBonsaiFiles, fmt.Sprintf("%s refused: %s %s %s, which may be or hold one of Bonsai's own files (%s): "+
				"no agent changes them by a shell line, so no count, brief, report or log line is reset or planted", s.rr.in.Tool,
				t.word, t.does(), quote(j.shown(abs), 120), quote(j.shown(o), 120)), "name the files or the folder one by one, clear "+
				"of Bonsai's own")
			d.Target = target(j.session, []string{abs})
			return d
		}
	}
	return allow(RuleShell, "")
}

// The task folder itself counts, since cp and mv put files there under names the line may not give.
func (s *shellRole) taskWrite(dir, p string, t writeTarget, glob, dots bool) Decision {
	forms, err := pathForms(dir, dir, p)
	if err != nil {
		return allow(RuleShell, "") // mayWrite has answered for a path that cannot be placed
	}
	for _, abs := range forms {
		if devicePath(abs) || adminShare(abs) != "" {
			continue
		}
		for _, folder := range s.taskFolders(abs) {
			// Letter case is ignored everywhere: where names keep it, only another folder's twin is refused too.
			if mayReach(abs, folder, t.tree, glob, true, dots) && !(glob && !t.tree && noTaskName(abs, folder)) {
				return s.taskRefusal(t, abs)
			}
		}
	}
	return allow(RuleShell, "")
}

func (s *shellRole) taskRefusal(t writeTarget, abs string) Decision {
	j := s.rr.j
	d := deny(RuleAllowsLine, fmt.Sprintf("%s refused: %s %s %s, which is, holds or may name a file in the project's task "+
		"folder, and no agent changes a task file by a shell line", s.rr.in.Tool, t.word, t.does(), quote(j.shown(abs), 120)),
		"move a task with bonsai task; change a task file's text with the file tools; name any other file or folder clear of "+
			"the task folder; "+allowsNext)
	d.Target = target(j.session, []string{abs})
	return d
}

func (s *shellRole) taskFolders(abs string) []string {
	j := s.rr.j
	if j.session == nil {
		return nil
	}
	var out []string
	add := func(root string, p *linkedProject) {
		if folder := docPlace(j.listsOf(p).cfg, "task"); folder != "" {
			at := filepath.Join(root, filepath.FromSlash(folder))
			out = appendNew(out, at)
			if r, err := resolve(at); err == nil {
				out = appendNew(out, r)
			}
		}
	}
	for _, p := range append([]*linkedProject{j.session, j.project(s.rr.main)}, j.chain(filepath.Join(abs, "x"))...) {
		if j.sameProject(p, j.session) || p.id() != "" && p.id() == j.session.id() {
			add(p.root, p)
			add(p.root, j.session)
		}
	}
	return out
}

// Task files all end in .md: */*/*.go reaches the folder's depth, and nothing in it.
func noTaskName(glob, folder string) bool {
	if mayReach(glob, folder, false, false, true, false) {
		return false
	}
	ext := path.Ext(filepath.ToSlash(glob))
	return ext != "" && !strings.ContainsAny(ext, "*?[") && !strings.EqualFold(ext, ".md")
}

// Only the main checkout is judged: its task files are the ones that grant. x has git's own -C read.
func (r *delRun) gitBack(x delExec, sub string, args []shWord) {
	rs := r.j.roleShell()
	if !rs.agent() {
		return
	}
	var after []shWord
	for i, w := range args {
		if w.text == "--" {
			args, after = args[:i], args[i+1:]
			break
		}
	}
	var paths []shWord
	if sub == "restore" {
		g := delParse(args, delOpt{short: "SWpqm", shortVal: "sU", long: []string{"staged", "worktree", "patch", "quiet", "merge",
			"ours", "theirs", "ignore-unmerged", "overlay", "no-overlay", "progress", "no-progress", "ignore-skip-worktree-bits",
			"pathspec-file-nul"}, longVal: []string{"source", "conflict", "unified", "inter-hunk-context", "pathspec-from-file"}, permute: true})
		if g.has("S", "staged") && !g.has("W", "worktree") {
			return // the index alone: no file changes
		}
		paths = g.ops
	} else {
		g := delParse(args, delOpt{short: "fqmpdlt", shortVal: "bBU", long: []string{"force", "quiet", "merge", "patch", "detach",
			"ours", "theirs", "overlay", "no-overlay", "progress", "no-progress", "guess", "no-guess", "ignore-skip-worktree-bits",
			"overwrite-ignore", "no-overwrite-ignore", "ignore-other-worktrees", "pathspec-file-nul", "no-track"},
			longVal: []string{"orphan", "conflict", "unified", "inter-hunk-context", "pathspec-from-file"},
			longOpt: []string{"track", "recurse-submodules"}, permute: true})
		paths = g.ops
		if len(paths) > 0 && !strings.ContainsAny(paths[0].text, "/*?[:") && !strings.HasSuffix(strings.ToLower(paths[0].text), ".md") {
			paths = paths[1:] // a branch or a commit
		}
	}
	for _, w := range append(append([]shWord(nil), paths...), after...) {
		for _, op := range delLiterals(delOps([]shWord{w}, x.d, false, true), x) {
			if op.expand || op.text == "" {
				continue
			}
			byShell := x.d == shBash && !w.quoted
			if strings.HasPrefix(op.text, ":") {
				byShell = false
				if delGitMagic(&op) != "" {
					magic, rest, _ := strings.Cut(op.text, ")")
					if !strings.HasPrefix(magic, ":(") || strings.Contains(magic, "exclude") {
						continue // it takes paths away
					}
					op.text, op.top = rest, strings.Contains(magic, "top")
				}
			}
			if x.d == shBash {
				delTildeOp(&op)
			}
			for _, dir := range r.dirsFor(x.dirs, op.text) {
				if op.top {
					dir = checkoutTop(dir)
				}
				if d := rs.gitTaskPath(dir, op.text, "git "+sub, byShell); !d.Allow {
					r.refuse(d)
					return
				}
			}
		}
	}
}

func (s *shellRole) gitTaskPath(dir, p, word string, byShell bool) Decision {
	forms, err := pathForms(dir, dir, p)
	if err != nil {
		return allow(RuleShell, "")
	}
	main := s.rr.j.project(s.rr.main)
	folder := docPlace(s.rr.j.listsOf(main).cfg, "task")
	if folder == "" {
		return allow(RuleShell, "")
	}
	at := filepath.Join(main.root, filepath.FromSlash(folder))
	for _, abs := range forms {
		owns := []string{at}
		if r, err := resolve(at); err == nil {
			owns = appendNew(owns, r)
		}
		for _, own := range owns {
			hit := mayReach(abs, own, false, byShell, true, true)
			if k := strings.IndexAny(abs, "*?["); k >= 0 && !byShell {
				// In git's own patterns a * crosses folders: only the text before the first one places it.
				head, in := strings.ToLower(filepath.ToSlash(abs[:k])), strings.ToLower(filepath.ToSlash(own))+"/"
				hit = strings.HasPrefix(head, in) || strings.HasPrefix(in, head)
			}
			if hit && !noTaskName(abs, own) {
				return s.taskRefusal(writeTarget{word: word}, abs)
			}
		}
	}
	return allow(RuleShell, "")
}
