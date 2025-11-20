package closelib

import (
	_ "embed"
	"os"

	"github.com/ebitengine/purego"
)

//go:embed libaddgo.so
var libgobin []byte

//go:embed libaddrs.so
var librsbin []byte

var libgo uintptr
var librs uintptr

func init() {
	tmpgo, err := os.CreateTemp("", "libaddgo-*.so")
	if err != nil {
		panic(err)
	}
	defer os.Remove(tmpgo.Name())
	_, err = tmpgo.Write(libgobin)
	if err != nil {
		panic(err)
	}
	tmpgo.Close()
	libgo, err = purego.Dlopen(tmpgo.Name(), purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		panic(err)
	}
	tmprs, err := os.CreateTemp("", "libaddrs-*.so")
	if err != nil {
		panic(err)
	}
	defer os.Remove(tmprs.Name())
	_, err = tmprs.Write(librsbin)
	if err != nil {
		panic(err)
	}
	tmprs.Close()
	librs, err = purego.Dlopen(tmprs.Name(), purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		panic(err)
	}
}

func AddGo(a, b int) int {
	var add func(int, int) int
	purego.RegisterLibFunc(&add, libgo, "add")
	return add(a, b)
}

func AddRs(a, b int) int {
	var add func(int, int) int
	purego.RegisterLibFunc(&add, librs, "add")
	return add(a, b)
}
