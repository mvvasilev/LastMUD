package ansiutils

const (
	ClearScreen           = "\x1b[2J"
	ClearLine             = "\x1b[K"
	MoveCursorStartOfLine = "\x1b[G"
	SaveCursorPosition    = "\x1b[s"
	RestoreCursorPosition = "\x1b[u"
	ScrollUp              = "\x1b[1S"
	MoveCursorUpOne       = "\x1b[1A"
	MoveCursorRightOne    = "\x1b[1C"
	MoveCursorLeftOne     = "\x1b[1D"
)
