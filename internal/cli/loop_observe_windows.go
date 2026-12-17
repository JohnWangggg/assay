package cli

import (
	"os"
	"syscall"
)

func openObservation(path string) (*os.File, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	var info syscall.ByHandleFileInformation
	if syscall.GetFileInformationByHandle(syscall.Handle(f.Fd()), &info) != nil || info.NumberOfLinks != 1 {
		f.Close()
		return nil, os.ErrInvalid
	}
	return f, nil
}
