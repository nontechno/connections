//go:build !windows && !linux && !unix && !darwin
// +build !windows,!linux,!unix,!darwin

package connections

func Register(name string) {
}

func RegisterOneOf(name string) {
}

func Deregister() {
}

func AddIncoming(kind string, address string) int {
	return 0
}

func AddOutgoing(kind string, address string) int {
	return 0
}

func Remove(connection int) {
}
