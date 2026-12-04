package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_OSSL_Free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998008, 0, 4)))
	if v4 != 0 {
		v5 = int32(0)
		m.T0[v4].(func(*base.Module, int32, int32, int32))(m, l0, v5, v5)
		mBase = m.M
		v8 = m.ExcPending
		if v8 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}
func F_opendir(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v58 int64
	_ = v58
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v79 int64
	_ = v79
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v91 int64
	_ = v91
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v117 int32
	_ = v117
	v2 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v13 = m.G1
	v15 = v13 + int32(328)
	v18 = F___wasilibc_find_relpath_alloc(m, l0, v9+int32(12), v15, v13+int32(332))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		if v18 == int32(-1) {
			v24 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(44)
			v117 = int32(0)
			m.G0 = v9 + int32(16)
			return v117
		} else {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
			v30 = F___wasilibc_nocwd_openat_nomode(m, v18, v28, int32(67117060))
			mBase = m.M
			if v30 == int32(-1) {
				v109 = v2
				v117 = v109
				m.G0 = v9 + int32(16)
				return v117
			} else {
				v33 = m.G0
				v35 = v33 - int32(16)
				m.G0 = v35
				v38 = F___wrap_malloc(m, int32(40))
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					return int32(0)
				} else {
					if v38 == int32(0) {
						v101 = v2
						m.G0 = v35 + int32(16)
						if v101 != 0 {
							v109 = v101
						} else {
							v106 = F___wrap_close(m, v30)
							mBase = m.M
							v109 = int32(0)
						}
						v117 = v109
						m.G0 = v9 + int32(16)
						return v117
					} else {
						v43 = F___wrap_malloc(m, int32(4096))
						mBase = m.M
						v44 = m.ExcPending
						if v44 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4))) = v43
							if v43 == int32(0) {
								if v38 == int32(0) {
								} else {
									v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v51 == int32(0) {
									} else {
										v55 = F_malloc_usable_size(m, v38)
										mBase = m.M
										v58 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v55))
									}
								}
								F_dlfree(m, v38)
								mBase = m.M
								v101 = v2
							} else {
								v64 = F___wasi_fd_readdir(m, v30, v43, int32(4096), int64(0), v35+int32(12))
								mBase = m.M
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 28, 4))) = v65
								if v64 != 0 {
									v67 = m.G1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v64
									if v43 == int32(0) {
									} else {
										v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v72 == int32(0) {
										} else {
											v76 = F_malloc_usable_size(m, v43)
											mBase = m.M
											v79 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v76))
										}
									}
									F_dlfree(m, v43)
									mBase = m.M
									if v38 == int32(0) {
									} else {
										v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v84 == int32(0) {
										} else {
											v88 = F_malloc_usable_size(m, v38)
											mBase = m.M
											v91 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v88))
										}
									}
									F_dlfree(m, v38)
									mBase = m.M
									v101 = int32(0)
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 32, 8))) = int64(4294967296)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 8))) = int64(17592186044416)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 8))) = int64(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = v30
									v101 = v38
								}
							}
							m.G0 = v35 + int32(16)
							if v101 != 0 {
								v109 = v101
							} else {
								v106 = F___wrap_close(m, v30)
								mBase = m.M
								v109 = int32(0)
							}
							v117 = v109
							m.G0 = v9 + int32(16)
							return v117
						}
					}
				}
			}
		}
	}
}
