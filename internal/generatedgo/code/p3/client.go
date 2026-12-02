package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_init_client_errs(m *base.Module) {
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	v4 = F_my_error_register(m, int32(1930), int32(2000), int32(2061))
	v5 = m.ExcPending
	if v5 != 0 {
		return
	} else {
		return
	}
}
func F_send_client_connect_attrs(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v14 int64
	_ = v14
	var v16 int64
	_ = v16
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v35 int64
	_ = v35
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int64
	_ = v74
	var v83 int32
	_ = v83
	var v90 int32
	_ = v90
	var v93 int64
	_ = v93
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int64
	_ = v107
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v126 int64
	_ = v126
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	v3 = int32(0)
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 738, 1))))
	if v8&int32(16) == v3 {
		v143 = l1
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
		if v13 != 0 {
			v14 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 84, 4))))
			v16 = v14
		} else {
			v16 = int64(0)
		}
		if base.Ui64(v16) <= base.Ui64(int64(250)) {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v16)
			v44 = l1 + int32(1)
		} else {
			if base.Ui64(v16) <= base.Ui64(int64(65535)) {
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 2))) = uint16(v16)
				v25 = int32(252)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v25)
				v44 = l1 + int32(3)
			} else {
				if base.Ui64(v16) <= base.Ui64(int64(16777215)) {
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 2))) = uint16(v16)
					v32 = int32(253)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v32)
					v35 = int64(base.Ui64(v16) >> (uint(int64(16)) % 64))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))) = uint8(v35)
					v44 = l1 + int32(4)
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 8))) = v16
					v40 = int32(254)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v40)
					v44 = l1 + int32(9)
				}
			}
		}
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
		if v45 == int32(0) {
			v143 = v44
		} else {
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 28, 4)))
			if v48 == int32(0) {
				v143 = v44
			} else {
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 32, 4)))
				if v51 == int32(0) {
					v143 = v44
				} else {
					v55 = v45 + int32(20)
					v57 = v44
					v60 = v3
					for {
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 12, 4)))
						if base.Ui32(v60) < base.Ui32(v64) {
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 20, 4)))
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v60*int32(12))), 8, 4)))
							v71 = v70
						} else {
							v71 = int32(0)
						}
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
						v74 = base.I64_extend_i32_u(v73)
						if base.Ui64(v74) <= base.Ui64(int64(250)) {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))) = uint8(v74)
							v102 = v57 + int32(1)
						} else {
							if base.Ui64(v74) <= base.Ui64(int64(65535)) {
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 1, 2))) = uint16(v74)
								v83 = int32(252)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))) = uint8(v83)
								v102 = v57 + int32(3)
							} else {
								if base.Ui64(v74) <= base.Ui64(int64(16777215)) {
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 1, 2))) = uint16(v74)
									v90 = int32(253)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))) = uint8(v90)
									v93 = int64(base.Ui64(v74) >> (uint(int64(16)) % 64))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 3, 1))) = uint8(v93)
									v102 = v57 + int32(4)
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 1, 8))) = v74
									v98 = int32(254)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))) = uint8(v98)
									v102 = v57 + int32(9)
								}
							}
						}
						if v73 != 0 {
							base.MemoryCopy(m, v102, v72, v73)
						} else {
						}
						v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 8, 4)))
						v105 = v102 + v73
						v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 12, 4)))
						v107 = base.I64_extend_i32_u(v106)
						if base.Ui64(v107) <= base.Ui64(int64(250)) {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v107)
							v135 = v105 + int32(1)
						} else {
							if base.Ui64(v107) <= base.Ui64(int64(65535)) {
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 1, 2))) = uint16(v107)
								v116 = int32(252)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v116)
								v135 = v105 + int32(3)
							} else {
								if base.Ui64(v107) <= base.Ui64(int64(16777215)) {
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 1, 2))) = uint16(v107)
									v123 = int32(253)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v123)
									v126 = int64(base.Ui64(v107) >> (uint(int64(16)) % 64))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 3, 1))) = uint8(v126)
									v135 = v105 + int32(4)
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 1, 8))) = v107
									v131 = int32(254)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v131)
									v135 = v105 + int32(9)
								}
							}
						}
						if v106 != 0 {
							base.MemoryCopy(m, v135, v104, v106)
						} else {
						}
						v137 = v106 + v135
						v139 = v60 + int32(1)
						v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 32, 4)))
						if base.Ui32(v139) < base.Ui32(v140) {
							v57 = v137
							v60 = v139
							continue
						} else {
							break
						}
						break
					}
					v143 = v137
				}
			}
		}
	}
	return v143
}
