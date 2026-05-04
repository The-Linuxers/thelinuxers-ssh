package tui

func pageContent(p page) string {
	switch p {
	case pageHome:
		return `Welcome to TheLinuxers — over SSH.

You're connected to ssh.thelinuxers.com, a tiny terminal portal
served by a Go program using charmbracelet's Wish + Bubble Tea.

Use the menu on the left or the number keys (1-7) to navigate.
Press 'q' to disconnect.`
	case pageAbout:
		return `About TheLinuxers
─────────────────

TheLinuxers is a community of folks who like Linux, the terminal,
and building things together in the open.

We share what we learn, run study sessions, and tinker with
open-source tools. Everyone is welcome — beginners especially.`
	case pageTeam:
		return `Team
────

· Maintainers — keep the lights on
· Mentors     — answer the hard questions
· Members     — show up, build, and break things together

Want to be listed here? See the Contact tab.`
	case pageProjects:
		return `Projects
────────

· thelinuxers-ssh   this TUI you're looking at right now
· dotfiles          shared shell + editor config
· workshops         hands-on learning material

Pull requests welcome on every repo.`
	case pageEvents:
		return `Events
──────

We run casual meetups, install fests, and the occasional
late-night CTF. Schedule lives on the website.

Got an idea for a session? Pitch it in #events.`
	case pageContact:
		return `Contact
───────

· web      thelinuxers.com
· ssh      ssh thelinuxers.com
· email    hello@thelinuxers.com
· chat     #thelinuxers (ask for an invite)`
	case pageHelp:
		return `Keybindings
───────────

  ↑ / k        previous tab
  ↓ / j        next tab
  1 .. 7       jump to tab
  ?            this help screen
  q / esc      disconnect

Built with Go, Wish, and Bubble Tea.`
	}
	return ""
}
