package common

import (
	"fmt"
	"runtime"
	"sync"
)

var onceMap = make(map[string]bool)
var m sync.Mutex

func DoOnce(name string, f func()) {
	pc, _, _, _ := runtime.Caller(1)
	signature := runtime.FuncForPC(pc).Name()
	m.Lock()
	if done := onceMap[signature]; done {
		m.Unlock()
		return
	}
	fmt.Printf("init %v, signiture: %v\n", name, signature)
	onceMap[signature] = true
	m.Unlock()
	f()
}
