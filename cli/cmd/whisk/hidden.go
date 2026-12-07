package main

func hiddenReader(isTerminal bool, read func() ([]byte, error)) func() ([]byte, error) {
	if !isTerminal {
		return nil
	}
	return read
}
