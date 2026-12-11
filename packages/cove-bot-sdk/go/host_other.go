//go:build !wasip1

package covebot

import "errors"

func init() {
	hostCall = func(string, []byte) ([]byte, error) {
		return nil, errors.New("covebot: not running inside Cove; use SetTestHost in tests")
	}
}
