package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_exec_UNDO_LOGREC_UNDO_BULK_INSERT(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
	var v18 int64
	_ = v18
	var v21 int64
	_ = v21
	var v25 int64
	_ = v25
	var v31 int64
	_ = v31
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v77 int64
	_ = v77
	var v80 int64
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = F_get_MARIA_HA_from_UNDO_record(m, l0)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v15 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 4))))
		v18 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(22))), 0, 1))))
		v21 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 2))))
		v25 = v15 | (v18<<(uint(int64(48))%64) | v21<<(uint(int64(32))%64))
		if v11 == int32(0) {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8))) = v25
			if v25 == int64(0) {
				v31 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 103, 1))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 8))) = v31 << (uint(int64(56)) % 64)
			} else {
			}
			v36 = int32(27394328)
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394328, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394328, 0, 4))) = v38 + int32(1)
			v87 = int32(0)
			m.G0 = v9 + int32(16)
			return v87
		} else {
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 336, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 336, 4))) = v43 | int32(393)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l1
			v48 = m.G0
			v50 = v48 - int32(16)
			m.G0 = v50
			v52 = int32(1)
			v53 = F_maria_delete_all_rows(m, v11)
			mBase = m.M
			v54 = m.ExcPending
			if v54 != 0 {
				return int32(0)
			} else {
				if v53 != 0 {
					v71 = v52
					m.G0 = v50 + int32(16)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = int32(0)
					v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = uint32(v77)
					v80 = int64(base.Ui64(v77) >> (uint(int64(32)) % 64))
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = uint32(v80)
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
					F_tprint(m, v83, int32(8949170), v9)
					mBase = m.M
					v86 = m.ExcPending
					if v86 != 0 {
						return int32(0)
					} else {
						v87 = v71
						m.G0 = v9 + int32(16)
						return v87
					}
				} else {
					v55 = F_maria_enable_indexes(m, v11)
					mBase = m.M
					v56 = m.ExcPending
					if v56 != 0 {
						return int32(0)
					} else {
						if v55 != 0 {
							v71 = v52
							m.G0 = v50 + int32(16)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = int32(0)
							v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = uint32(v77)
							v80 = int64(base.Ui64(v77) >> (uint(int64(32)) % 64))
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = uint32(v80)
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
							F_tprint(m, v83, int32(8949170), v9)
							mBase = m.M
							v86 = m.ExcPending
							if v86 != 0 {
								return int32(0)
							} else {
								v87 = v71
								m.G0 = v9 + int32(16)
								return v87
							}
						} else {
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
							v59 = F__ma_state_info_write(m, v57, int32(7))
							mBase = m.M
							v60 = m.ExcPending
							if v60 != 0 {
								return int32(0)
							} else {
								if v59 != 0 {
									v71 = v52
									m.G0 = v50 + int32(16)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = int32(0)
									v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = uint32(v77)
									v80 = int64(base.Ui64(v77) >> (uint(int64(32)) % 64))
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = uint32(v80)
									v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
									F_tprint(m, v83, int32(8949170), v9)
									mBase = m.M
									v86 = m.ExcPending
									if v86 != 0 {
										return int32(0)
									} else {
										v87 = v71
										m.G0 = v9 + int32(16)
										return v87
									}
								} else {
									v62 = int32(0)
									v67 = F__ma_write_clr(m, v11, v25, int32(39), v62, v62, v50+int32(8), v62)
									mBase = m.M
									v68 = m.ExcPending
									if v68 != 0 {
										return int32(0)
									} else {
										v71 = base.B2i32(v67 != int32(0))
										m.G0 = v50 + int32(16)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = int32(0)
										v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
										*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = uint32(v77)
										v80 = int64(base.Ui64(v77) >> (uint(int64(32)) % 64))
										*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = uint32(v80)
										v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
										F_tprint(m, v83, int32(8949170), v9)
										mBase = m.M
										v86 = m.ExcPending
										if v86 != 0 {
											return int32(0)
										} else {
											v87 = v71
											m.G0 = v9 + int32(16)
											return v87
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
