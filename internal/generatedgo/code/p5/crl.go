package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_InitCRL(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	if l1 != 0 {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
		v6 = v4
	} else {
		v6 = int32(0)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v6
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(0)
	v17 = F_pthread_mutex_init(m, l0+int32(12), int32(0))
	mBase = m.M
	if v17 != 0 {
		v22 = int32(-106)
	} else {
		v19 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v19
		v22 = v19
	}
	return v22
}
func F_StoreCRL(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v4
	v13 = int32(-173)
	if l0 == v4 {
		v62 = v13
		m.G0 = v9 + int32(16)
		return v62
	} else {
		if l1 == int32(0) {
			v62 = v13
			m.G0 = v9 + int32(16)
			return v62
		} else {
			v21 = F_BufferStoreCRL(m, l0, int32(0), v9+int32(12), l2)
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				if v21 != int32(1) {
					v62 = v21
					m.G0 = v9 + int32(16)
					return v62
				} else {
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
					v28 = F_wolfSSL_Malloc(m, v27)
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						return int32(0)
					} else {
						if v28 == int32(0) {
							v62 = int32(-125)
							m.G0 = v9 + int32(16)
							return v62
						} else {
							v35 = F_BufferStoreCRL(m, l0, v28, v9+int32(12), l2)
							mBase = m.M
							v36 = m.ExcPending
							if v36 != 0 {
								return int32(0)
							} else {
								if v35 != int32(1) {
									v57 = v35
									F_wolfSSL_Free(m, v28)
									mBase = m.M
									v59 = m.ExcPending
									if v59 != 0 {
										return int32(0)
									} else {
										v62 = v57
										m.G0 = v9 + int32(16)
										return v62
									}
								} else {
									v40 = F_fopen(m, l1, int32(8707411))
									mBase = m.M
									v41 = m.ExcPending
									if v41 != 0 {
										return int32(0)
									} else {
										if v40 == int32(0) {
											v57 = int32(-463)
											F_wolfSSL_Free(m, v28)
											mBase = m.M
											v59 = m.ExcPending
											if v59 != 0 {
												return int32(0)
											} else {
												v62 = v57
												m.G0 = v9 + int32(16)
												return v62
											}
										} else {
											v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
											v47 = F_fwrite(m, v28, int32(1), v46, v40)
											mBase = m.M
											v48 = m.ExcPending
											if v48 != 0 {
												return int32(0)
											} else {
												v49 = F_fclose(m, v40)
												mBase = m.M
												v50 = m.ExcPending
												if v50 != 0 {
													return int32(0)
												} else {
													if v46 == v47 {
														v54 = int32(1)
													} else {
														v54 = int32(-379)
													}
													v57 = v54
													F_wolfSSL_Free(m, v28)
													mBase = m.M
													v59 = m.ExcPending
													if v59 != 0 {
														return int32(0)
													} else {
														v62 = v57
														m.G0 = v9 + int32(16)
														return v62
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
