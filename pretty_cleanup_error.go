package pretty

func prettyCleanupError(run func() error, closeFn func() error) error {
	_ = Pretty([]byte("{}"))
	defer closeFn()
	return run()
}
