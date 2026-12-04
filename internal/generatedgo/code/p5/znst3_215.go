package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__215__num_get_floatB8ne200100IeEET_PKcS3_Rj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v7 int64
	_ = v7
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int64
	_ = v37
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v90 int32
	_ = v90
	var v91 int64
	_ = v91
	var v92 int64
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v105 int64
	_ = v105
	var v106 int64
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v117 int64
	_ = v117
	var v118 int64
	_ = v118
	var v123 int64
	_ = v123
	var v124 int64
	_ = v124
	v7 = int64(0)
	v14 = m.G0
	v16 = v14 - int32(32)
	m.G0 = v16
	if l1 != l2 {
		v19 = m.G1
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
		v21 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v21
		v25 = base.AtomicLoad32_8u(m, int32(27464524), v21)
		if v25&int32(1) != 0 {
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4)))
			v55 = v16 + int32(28)
			v56 = m.G0
			v58 = v56 - int32(160)
			m.G0 = v58
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 64, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 28, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 32, 4))) = int32(-1)
			v65 = v58 + int32(24)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 104, 8))) = int64(0)
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 40, 4)))
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 112, 8))) = base.I64_extend_i32_s(v70 - v71)
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 100, 4))) = v75
			F___floatscan(m, v58, v58+int32(24), int32(2), int32(1))
			mBase = m.M
			v90 = m.ExcPending
			if v90 != 0 {
				return
			} else {
				v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 8)))
				v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8)))
				if v55 != 0 {
					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 136, 4)))
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 28, 4)))
					v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 64, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = v93 + (l1 + (v94 - v95))
				} else {
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = v91
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = v92
				m.G0 = v58 + int32(160)
				v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8)))
				v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
				v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
				if v107 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v20
					v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
					if v111 == l2 {
						v123 = v105
						v124 = v106
					} else {
						v117 = v7
						v118 = v7
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(4)
						v123 = v118
						v124 = v117
					}
				} else {
					v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
					if v113 != l2 {
						v117 = v7
						v118 = v7
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(4)
						v123 = v118
						v124 = v117
					} else {
						if v107 != int32(68) {
							v123 = v105
							v124 = v106
						} else {
							v117 = v106
							v118 = v105
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(4)
							v123 = v118
							v124 = v117
						}
					}
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v124
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v123
				m.G0 = v16 + int32(32)
				return
			}
		} else {
			v29 = F___cxa_guard_acquire(m, int32(27464524))
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return
			} else {
				if v29 == int32(0) {
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4)))
					v55 = v16 + int32(28)
					v56 = m.G0
					v58 = v56 - int32(160)
					m.G0 = v58
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 64, 4))) = l1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 28, 4))) = l1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 32, 4))) = int32(-1)
					v65 = v58 + int32(24)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 104, 8))) = int64(0)
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 40, 4)))
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 112, 8))) = base.I64_extend_i32_s(v70 - v71)
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 100, 4))) = v75
					F___floatscan(m, v58, v58+int32(24), int32(2), int32(1))
					mBase = m.M
					v90 = m.ExcPending
					if v90 != 0 {
						return
					} else {
						v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 8)))
						v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8)))
						if v55 != 0 {
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 136, 4)))
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 28, 4)))
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 64, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = v93 + (l1 + (v94 - v95))
						} else {
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = v91
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = v92
						m.G0 = v58 + int32(160)
						v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8)))
						v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
						v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
						if v107 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v20
							v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
							if v111 == l2 {
								v123 = v105
								v124 = v106
							} else {
								v117 = v7
								v118 = v7
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(4)
								v123 = v118
								v124 = v117
							}
						} else {
							v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
							if v113 != l2 {
								v117 = v7
								v118 = v7
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(4)
								v123 = v118
								v124 = v117
							} else {
								if v107 != int32(68) {
									v123 = v105
									v124 = v106
								} else {
									v117 = v106
									v118 = v105
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(4)
									v123 = v118
									v124 = v117
								}
							}
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v124
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v123
						m.G0 = v16 + int32(32)
						return
					}
				} else {
					v34 = F___newlocale(m, int32(8796641))
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						v36 = int32(m.ExcTag)
						v37 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v16
						F___cxa_guard_abort(m, int32(27464524))
						mBase = m.M
						v42 = m.ExcPending
						if v42 != 0 {
						} else {
							{
								m.ExcTag = uint32(v36)
								m.ExcVals[0] = uint64(v37)
								m.ExcPending = 1
							}
						}
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4))) = v34
						F___cxa_guard_release(m, int32(27464524))
						mBase = m.M
						v50 = m.ExcPending
						if v50 != 0 {
							return
						} else {
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4)))
							v55 = v16 + int32(28)
							v56 = m.G0
							v58 = v56 - int32(160)
							m.G0 = v58
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 64, 4))) = l1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 28, 4))) = l1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 32, 4))) = int32(-1)
							v65 = v58 + int32(24)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 104, 8))) = int64(0)
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 40, 4)))
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 112, 8))) = base.I64_extend_i32_s(v70 - v71)
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 100, 4))) = v75
							F___floatscan(m, v58, v58+int32(24), int32(2), int32(1))
							mBase = m.M
							v90 = m.ExcPending
							if v90 != 0 {
								return
							} else {
								v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 8)))
								v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8)))
								if v55 != 0 {
									v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 136, 4)))
									v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 28, 4)))
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 64, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = v93 + (l1 + (v94 - v95))
								} else {
								}
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = v91
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = v92
								m.G0 = v58 + int32(160)
								v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8)))
								v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
								v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
								if v107 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v20
									v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
									if v111 == l2 {
										v123 = v105
										v124 = v106
									} else {
										v117 = v7
										v118 = v7
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(4)
										v123 = v118
										v124 = v117
									}
								} else {
									v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
									if v113 != l2 {
										v117 = v7
										v118 = v7
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(4)
										v123 = v118
										v124 = v117
									} else {
										if v107 != int32(68) {
											v123 = v105
											v124 = v106
										} else {
											v117 = v106
											v118 = v105
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(4)
											v123 = v118
											v124 = v117
										}
									}
								}
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v124
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v123
								m.G0 = v16 + int32(32)
								return
							}
						}
					}
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(4)
		v123 = v7
		v124 = v7
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v124
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v123
		m.G0 = v16 + int32(32)
		return
	}
}
