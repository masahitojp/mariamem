package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___libc_sigaction(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v72 int64
	_ = v72
	var v78 int32
	_ = v78
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int64
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v127 int64
	_ = v127
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	v10 = m.G0
	v12 = v10 - int32(48)
	m.G0 = v12
	if l1 != 0 {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		if base.Ui32(v14) <= base.Ui32(int32(1)) {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			v62 = v17
		} else {
			v18 = int32(1)
			v20 = l0 - v18
			v27 = int32(base.Ui32(v20)>>(uint(int32(3))%32))&int32(536870908) + int32(18772216)
			for {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
				v40 = base.AtomicRmwCmpxchg32(m, v27, int32(0), v37, v37|v18<<(uint(v20)%32))
				if v37 != v40 {
					continue
				} else {
					break
				}
				break
			}
			v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18772160, 0, 1))))
			if v43 != 0 {
			} else {
				v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18773544, 0, 1))))
				if v45&int32(1) != 0 {
				} else {
					v49 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18773544, 0, 1))) = uint8(v49)
				}
			}
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			if v51&int32(268435456) != 0 {
				v62 = v51
			} else {
				v54 = base.AtomicFence(m)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773548, 0, 4))) = int32(1)
				v58 = base.AtomicFence(m)
				v62 = v51
			}
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4))) = v14
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = v62 | int32(67108864)
		v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 8))) = v72
		if v62&int32(4) != 0 {
			v78 = int32(6)
		} else {
			v78 = int32(7)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4))) = v78
	} else {
	}
	v89 = int32(0)
	v93 = base.AtomicRmwCmpxchg32(m, v89, int32(18773552), v89, int32(1))
	if v93 == v89 {
		F___wasi_callback_signal(m, int32(8578681))
		mBase = m.M
	} else {
	}
	v98 = int32(28)
	if base.Ui32(l0-int32(32)) < base.Ui32(int32(3)) {
		v155 = v98
	} else {
		if base.Ui32(l0-int32(65)) < base.Ui32(int32(-64)) {
			v155 = v98
		} else {
			F___lock(m, int32(18772224))
			mBase = m.M
			v110 = l0 * int32(20)
			v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 18772240, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v111
			v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 18772244, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v113
			v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 18772248, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v115
			v117 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 18772252, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v117
			if l1 != 0 {
				v120 = v110 + int32(18772240)
				v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = v121
				v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 4))) = v123
				v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4))) = v125
				v127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 12, 8))) = v127
			} else {
			}
			v130 = int32(18772224)
			v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772224, 0, 4)))
			if int32(0) <= v132 {
			} else {
				for {
					v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772224, 0, 4)))
					v141 = base.AtomicRmwCmpxchg32(m, v130, int32(0), v137, v137+int32(2147483647))
					if v137 != v141 {
						continue
					} else {
						break
					}
					break
				}
				if v137 == int32(-2147483647) {
				} else {
					F___wasilibc_futex_wake_wasix(m, v130, int32(1))
					mBase = m.M
				}
			}
			v149 = int32(0)
			if l2 == v149 {
				v155 = v149
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v113
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v111
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 8))) = v117
				v155 = v149
			}
		}
	}
	if base.Ui32(int32(-4095)) <= base.Ui32(v155) {
		v161 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4))) = int32(0) - v155
		v166 = int32(-1)
	} else {
		v166 = v155
	}
	m.G0 = v12 + int32(48)
	return v166
}
