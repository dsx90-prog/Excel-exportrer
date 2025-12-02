package excel

import (
	"os"
	"runtime"
	"runtime/pprof"
)

type defaultProfiler struct{}

func (p *defaultProfiler) StartProfile(cpuProfile, memProfile string) (func(), error) {
	if cpuProfile != "" {
		f, err := os.Create(cpuProfile)
		if err != nil {
			return nil, err
		}

		if err := pprof.StartCPUProfile(f); err != nil {
			f.Close()
			return nil, err
		}

		return func() {
			pprof.StopCPUProfile()
			f.Close()

			if memProfile != "" {
				f, err := os.Create(memProfile)
				if err != nil {
					return
				}
				runtime.GC()
				pprof.WriteHeapProfile(f)
				f.Close()
			}
		}, nil
	}
	return func() {}, nil
}
