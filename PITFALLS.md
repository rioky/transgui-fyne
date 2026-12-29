# Pitfalls

Things that look like bugs but are Fyne/driver behaviour, and the
knobs to turn if the feel regresses.

## Click sensitivity

The GLFW driver starts a drag after 2 px of movement while pressed
and then never fires `Tapped`, so most real clicks lose the tap. The
context-menu overlay (`internal/ui/overlay.go`) claims the drag and
synthesizes the tap on release when press and release stay within
half a row vertically of each other (horizontal wobble is ignored).
If clicks still feel dead, revisit this tolerance (or the 2 px GLFW
threshold itself) before touching anything else.

## Rapid successive clicks

With many fast clicks the 400 ms double-click window in
`overlay.Tapped` and the per-click `loadDetails` fetch may matter
more than the geometry above; the latter is applied per-fetch as
soon as it lands, guarded by `detailGen`. Probably a test-scenario
effect rather than a practical one, but worth re-checking if clicks
ever feel lost.
