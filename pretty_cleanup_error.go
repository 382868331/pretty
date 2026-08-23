package pretty

func prettyCleanupError(run func() error, closeFn func() error) (err error) {
	_ = Pretty([]byte("{}"))
	defer func() {
		if closeErr := closeFn(); err == nil && closeErr != nil { err = closeErr }
	}()
	return run()
}
