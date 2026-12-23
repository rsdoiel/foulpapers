package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"syscall"

	"github.com/glebarez/go-sqlite"
	"github.com/rsdoiel/foulpapers"
	"github.com/rsdoiel/foulpapers/annotate"
)

// Exit codes, per workspace DR-0003. 78 (config) is not used: nothing is read
// from a configuration file.
const (
	ExitOK           = 0
	ExitNegative     = 1
	ExitUsage        = 2
	ExitDataErr      = 65
	ExitNoInput      = 66
	ExitUnavailable  = 69
	ExitInternal     = 70
	ExitCantCreate   = 73
	ExitIO           = 74
	ExitTempFail     = 75
	ExitNoPermission = 77
)

// fail writes err as one line on stderr and returns its exit code.
func fail(stderr io.Writer, err error) int {
	fmt.Fprintf(stderr, "%s: %v\n", appName, err)
	return exitCode(err)
}

// exitCode classifies err. An error nothing here knows is ExitInternal.
func exitCode(err error) int {
	var se *sqlite.Error
	var pathErr *fs.PathError
	var sysErr *os.SyscallError
	switch {
	case errors.Is(err, foulpapers.ErrNoFinding):
		return ExitNegative
	case errors.Is(err, foulpapers.ErrNotProject), errors.Is(err, annotate.ErrInvalid),
		errors.Is(err, foulpapers.ErrOutsideProject), errors.Is(err, foulpapers.ErrNotMarkdown):
		return ExitUsage
	case errors.Is(err, annotate.ErrMalformed):
		return ExitDataErr
	case errors.Is(err, annotate.ErrHunspell):
		return ExitUnavailable
	// before SQLite: the OS refusing a database comes joined to its error
	case errors.Is(err, fs.ErrPermission):
		return ExitNoPermission
	case errors.As(err, &se):
		return sqliteExit(se.Code())
	// a directory where a file is needed, or the reverse, is a missing input
	case errors.Is(err, fs.ErrNotExist), errors.Is(err, syscall.EISDIR), errors.Is(err, syscall.ENOTDIR):
		return ExitNoInput
	case errors.Is(err, fs.ErrExist):
		return ExitCantCreate
	case errors.As(err, &pathErr), errors.As(err, &sysErr):
		return ExitIO
	}
	return ExitInternal
}

// sqliteExit maps a SQLite result code, extended or not.
func sqliteExit(code int) int {
	switch code & 0xff {
	case 5, 6: // busy, locked
		return ExitTempFail
	case 11, 19, 26: // corrupt, constraint, not a database
		return ExitDataErr
	}
	return ExitIO
}
