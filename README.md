# SkyTrack 

SkyTrack is a lightweight, terminal-based dashboard built with Go and the Charm Bracelet TUI framework (`bubbletea`, `lipgloss`). It allows Hypixel Skyblock players to track their farming sessions, active grinds, and coin progress directly from the command line using a vintage "Post-it Note" aesthetic.

##  Features

* **Session Recording:** Log game titles, custom hashtags, total coins earned, time elapsed, and an engagement rating.
* **Persistent Storage:** Auto-saves your entries to a local JSON file format (`skyblock_data.json`).
* **Profile Statistics:** Instantly view aggregated lifetime metrics like total coins gained and hours spent grinding.
* **Post-it Overview:** Scroll through previous logs and prune obsolete or incorrect notes with a single keystroke.

---

##  Installation

### On Debian / Ubuntu (via Built Package)

You can grab the latest pre-compiled stable release package from either our GitHub Releases page or our Open Build Service (OBS) repository.

Once downloaded, install the `.deb` package using:

```bash
sudo apt install ./skytrack_1.0.0_amd64.deb
```