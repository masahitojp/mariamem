package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__pcre2_update_classbits_8(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v42 int32
	_ = v42
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v104 int32
	_ = v104
	var v111 int32
	_ = v111
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v154 int32
	_ = v154
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v188 int32
	_ = v188
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v221 int32
	_ = v221
	var v224 int64
	_ = v224
	if l0 != int32(13) {
		v15 = l1 & int32(31)
		v16 = int32(0)
		v21 = int32(base.Ui32(l1)>>(uint(int32(3))%32)) & int32(536870908)
		v29 = v16
		v30 = l3
		for {
			v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v29)>>(uint(int32(6))%32))&int32(67108862))), 16104128, 2))))
			v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42<<(uint(int32(8))%32)+int32(16121536)+v29&int32(127)<<(uint(int32(1))%32))), 0, 2))))
			v56 = v52*int32(12) + int32(16085360)
			switch l0 {
			case 0:
				v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1, 1))))
				switch v58 - int32(5) {
				case 0, 4:
					v207 = int32(1)
				default:
					v207 = base.B2i32(v58 == int32(8))
				}
			case 1:
				v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1, 1))))
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63<<(uint(int32(2))%32))), 16073616, 4)))
				v207 = base.B2i32(v66 == l1)
			case 2:
				v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1, 1))))
				v207 = base.B2i32(l1 == v68)
			case 3:
				v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))))
				v207 = base.B2i32(l1 == v70)
			case 4:
				v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))))
				if v72 == l1 {
					v207 = int32(1)
				} else {
					v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 2))))
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(16081920)+v75&int32(1023)<<(uint(int32(2))%32))), 0, 4)))
					v207 = int32(base.Ui32(v81)>>(uint(v15)%32)) & int32(1)
				}
			case 5:
				v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1, 1))))
				v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85<<(uint(int32(2))%32))), 16073616, 4)))
				v207 = base.B2i32(v88&int32(-3) == int32(1))
			case 6, 7:
				v93 = int32(1)
				v95 = v29 - int32(9)
				if base.Ui32(int32(23)) < base.Ui32(v95) {
					if v29 == int32(133) {
						v207 = v93
					} else {
						if v29 == int32(160) {
							v207 = v93
						} else {
							v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1, 1))))
							v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200<<(uint(int32(2))%32))), 16073616, 4)))
							v207 = base.B2i32(v203 == int32(6))
						}
					}
				} else {
					if int32(1)<<(uint(v95)%32)&int32(8388639) == int32(0) {
						if v29 == int32(133) {
							v207 = v93
						} else {
							if v29 == int32(160) {
								v207 = v93
							} else {
								v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1, 1))))
								v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200<<(uint(int32(2))%32))), 16073616, 4)))
								v207 = base.B2i32(v203 == int32(6))
							}
						}
					} else {
						v207 = v93
					}
				}
			case 8:
				v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1, 1))))
				v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104<<(uint(int32(2))%32))), 16073616, 4)))
				v207 = base.B2i32(v104 == int32(16)) | (base.B2i32(v104 == int32(12)) | base.B2i32(v111&int32(-3) == int32(1)))
			default:
				v188 = int32(6)
				v207 = base.B2i32(base.Ui32(v29-int32(48)) < base.Ui32(int32(10))) | base.B2i32(base.Ui32(v29-int32(65)) < base.Ui32(v188)) | base.B2i32(base.Ui32(v29-int32(97)) < base.Ui32(v188))
			case 10:
				v207 = base.B2i32(v29 == int32(36)) | base.B2i32(v29&int32(223) == int32(64)) | base.B2i32(base.Ui32(int32(159)) < base.Ui32(v29))
			case 11:
				v128 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 2))))
				v207 = base.B2i32(l1 == int32(base.Ui32(v128)>>(uint(int32(11))%32)))
			case 12:
				v132 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 10, 2))))
				v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(16083824)+v132&int32(4095)<<(uint(int32(2))%32))), 0, 4)))
				v207 = int32(base.Ui32(v138)>>(uint(v15)%32)) & int32(1)
			case 14:
				v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1, 1))))
				v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142<<(uint(int32(2))%32))), 16073616, 4)))
				v207 = base.B2i32(v145 != int32(6)) & (base.B2i32(v142 == int32(1)) | base.B2i32(v145 != int32(0)))
			case 15:
				v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1, 1))))
				if base.Ui32(int32(253)) < base.Ui32((v154-int32(29))&int32(255)) {
					v207 = int32(0)
				} else {
					v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154<<(uint(int32(2))%32))), 16073616, 4)))
					v207 = base.B2i32(v154 == int32(1)) | base.B2i32(v166 != int32(0))
				}
			case 16:
				v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1, 1))))
				v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170<<(uint(int32(2))%32))), 16073616, 4)))
				v207 = base.B2i32(v173 == int32(4)) | base.B2i32(v173 == int32(5))&base.B2i32(base.Ui32(v29) < base.Ui32(int32(128)))
			}
			v210 = v29 & int32(7)
			if v207 != base.B2i32(l2 != v16) {
				v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
				v215 = v212 | int32(1)<<(uint(v210)%32)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))) = uint8(v215)
			} else {
			}
			v221 = v29 + int32(1)
			if v221 != int32(256) {
				v29 = v221
				v30 = v30 + base.B2i32(v210 == int32(7))
				continue
			} else {
				break
			}
			break
		}
	} else {
		if l2 != 0 {
		} else {
			v224 = int64(-1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 8))) = v224
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8))) = v224
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 8))) = v224
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = v224
		}
	}
	return
}
