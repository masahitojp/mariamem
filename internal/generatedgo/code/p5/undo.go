package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_exec_UNDO_LOGREC_UNDO_KEY_DELETE_WITH_ROOT(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int64
	_ = v17
	var v20 int64
	_ = v20
	var v23 int64
	_ = v23
	var v27 int64
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v39 int64
	_ = v39
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int64
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int64
	_ = v102
	var v105 int64
	_ = v105
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = F_get_MARIA_HA_from_UNDO_record(m, l0)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		v17 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 4))))
		v20 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(22))), 0, 1))))
		v23 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 2))))
		v27 = v17 | (v20<<(uint(int64(48))%64) | v23<<(uint(int64(32))%64))
		if v13 != 0 {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 336, 4)))
			if v29&int32(2) == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 336, 4))) = v29 | int32(393)
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(16))), 0, 4)))
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396532, 0, 4)))
				if base.Ui32(v57) < base.Ui32(v55) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396532, 0, 4))) = v55
					v61 = int32(27396528)
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
					v65 = F_my_realloc(m, v63, v55, int32(80))
					mBase = m.M
					v66 = m.ExcPending
					if v66 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4))) = v65
						v70 = v65
						if v70 != 0 {
							v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
							v75 = l0 + int32(16)
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
							v77 = F_translog_read_record(m, v72, int32(0), v76, v70)
							mBase = m.M
							v78 = m.ExcPending
							if v78 != 0 {
								return int32(0)
							} else {
								v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
								if v77 == v79 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = l1
									v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
									v92 = int32(9)
									v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
									v98 = F__ma_apply_undo_key_delete(m, v13, v27, v91+v92, v94-v92, int32(1))
									mBase = m.M
									v99 = m.ExcPending
									if v99 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = int32(0)
										v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
										*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = uint32(v102)
										v105 = int64(base.Ui64(v102) >> (uint(int64(32)) % 64))
										*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = uint32(v105)
										v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
										F_tprint(m, v108, int32(8950806), v11)
										mBase = m.M
										v111 = m.ExcPending
										if v111 != 0 {
											return int32(0)
										} else {
											v112 = v98
											m.G0 = v11 + int32(16)
											return v112
										}
									}
								} else {
									v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
									F_eprint(m, v83, int32(8661303), int32(0))
									mBase = m.M
									v87 = m.ExcPending
									if v87 != 0 {
										return int32(0)
									} else {
										v112 = int32(1)
										m.G0 = v11 + int32(16)
										return v112
									}
								}
							}
						} else {
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
							F_eprint(m, v83, int32(8661303), int32(0))
							mBase = m.M
							v87 = m.ExcPending
							if v87 != 0 {
								return int32(0)
							} else {
								v112 = int32(1)
								m.G0 = v11 + int32(16)
								return v112
							}
						}
					}
				} else {
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
					v70 = v69
					if v70 != 0 {
						v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
						v75 = l0 + int32(16)
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
						v77 = F_translog_read_record(m, v72, int32(0), v76, v70)
						mBase = m.M
						v78 = m.ExcPending
						if v78 != 0 {
							return int32(0)
						} else {
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
							if v77 == v79 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = l1
								v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
								v92 = int32(9)
								v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
								v98 = F__ma_apply_undo_key_delete(m, v13, v27, v91+v92, v94-v92, int32(1))
								mBase = m.M
								v99 = m.ExcPending
								if v99 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = int32(0)
									v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = uint32(v102)
									v105 = int64(base.Ui64(v102) >> (uint(int64(32)) % 64))
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = uint32(v105)
									v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
									F_tprint(m, v108, int32(8950806), v11)
									mBase = m.M
									v111 = m.ExcPending
									if v111 != 0 {
										return int32(0)
									} else {
										v112 = v98
										m.G0 = v11 + int32(16)
										return v112
									}
								}
							} else {
								v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
								F_eprint(m, v83, int32(8661303), int32(0))
								mBase = m.M
								v87 = m.ExcPending
								if v87 != 0 {
									return int32(0)
								} else {
									v112 = int32(1)
									m.G0 = v11 + int32(16)
									return v112
								}
							}
						}
					} else {
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
						F_eprint(m, v83, int32(8661303), int32(0))
						mBase = m.M
						v87 = m.ExcPending
						if v87 != 0 {
							return int32(0)
						} else {
							v112 = int32(1)
							m.G0 = v11 + int32(16)
							return v112
						}
					}
				}
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8))) = v27
				if v27 == int64(0) {
					v39 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 103, 1))))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 8))) = v39 << (uint(int64(56)) % 64)
				} else {
				}
				v44 = int32(27396504)
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396504, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396504, 0, 4))) = v46 + int32(1)
				v112 = int32(0)
				m.G0 = v11 + int32(16)
				return v112
			}
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8))) = v27
			if v27 == int64(0) {
				v39 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 103, 1))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 8))) = v39 << (uint(int64(56)) % 64)
			} else {
			}
			v44 = int32(27396504)
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396504, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396504, 0, 4))) = v46 + int32(1)
			v112 = int32(0)
			m.G0 = v11 + int32(16)
			return v112
		}
	}
}
