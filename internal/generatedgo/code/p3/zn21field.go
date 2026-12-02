package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN21Field_blob_compressed5storeEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int64
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	v5 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 88, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l3
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 2))) = uint16(v5)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	if base.Ui32(l1) < base.Ui32(v23) {
		v34 = l2*v15 + int32(1)
		v42 = base.I32_wrap_i64(int64(-1)<<(uint(base.I64_extend_i32_u(v13<<(uint(int32(3))%32)))%64)) ^ int32(-1)
		if base.Ui32(v34) < base.Ui32(v42) {
			v44 = v34
		} else {
			v44 = v42
		}
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
		if v45 != 0 {
			v48 = base.B2i32(base.Ui32(v44) <= base.Ui32(v45))
		} else {
			v48 = int32(0)
		}
		if v48 == int32(0) {
			v53 = F__ZN13Binary_string10real_allocEm(m, l0+int32(156), v44)
			mBase = m.M
			v54 = m.ExcPending
			if v54 != 0 {
				v64 = int32(m.ExcTag)
				v65 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v11
				v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
				if v68 == int32(1) {
					v71 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v71)
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
					F_my_free(m, v73)
					mBase = m.M
					v75 = m.ExcPending
					if v75 != 0 {
						m.ExcPending = 0
						m.G0 = v11
						F__ZSt9terminatev(m)
						mBase = m.M
						v83 = m.ExcPending
						if v83 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v64)
							m.ExcVals[0] = uint64(v65)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v64)
						m.ExcVals[0] = uint64(v65)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				if v53 != 0 {
					v88 = int32(-1)
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v90 = int32(0)
					v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
					switch v91 - int32(1) {
					case 0:
						v94 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))) = uint8(v94)
						v121 = v90
						v122 = v89
						v123 = v88
					case 1:
						v96 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 2))) = uint16(v96)
						v121 = v90
						v122 = v89
						v123 = v88
					case 2:
						v98 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 2, 1))) = uint8(v98)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 2))) = uint16(v98)
						v121 = v90
						v122 = v89
						v123 = v88
					case 3:
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = int32(0)
						v121 = v90
						v122 = v89
						v123 = v88
					default:
						v121 = v90
						v122 = v89
						v123 = v88
					case 7:
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 8))) = int64(0)
						v121 = v90
						v122 = v89
						v123 = v88
					}
					v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+v126)), 0, 4))) = v121
					v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
					if v129 == int32(1) {
						v132 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v132)
						v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
						F_my_free(m, v134)
						mBase = m.M
						v136 = m.ExcPending
						if v136 != 0 {
							m.ExcPending = 0
							m.G0 = v11
							F__ZSt9terminatev(m)
							mBase = m.M
							v142 = m.ExcPending
							if v142 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v11 + int32(32)
							return v123
						}
					} else {
						m.G0 = v11 + int32(32)
						return v123
					}
				} else {
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
					v59 = F__ZN13Field_longstr8compressEPcjPKcjjPjPK15charset_info_stm(m, l0, v55, v44, v56, l2, v42, v11+int32(28), l3, l2)
					mBase = m.M
					v60 = m.ExcPending
					if v60 != 0 {
						v64 = int32(m.ExcTag)
						v65 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v11
						v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
						if v68 == int32(1) {
							v71 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v71)
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
							F_my_free(m, v73)
							mBase = m.M
							v75 = m.ExcPending
							if v75 != 0 {
								m.ExcPending = 0
								m.G0 = v11
								F__ZSt9terminatev(m)
								mBase = m.M
								v83 = m.ExcPending
								if v83 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v64)
									m.ExcVals[0] = uint64(v65)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v64)
								m.ExcVals[0] = uint64(v65)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
						v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
						v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
						switch v109 - int32(1) {
						case 0:
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))) = uint8(v108)
							v121 = v107
							v122 = v106
							v123 = v59
						case 1:
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 2))) = uint16(v108)
							v121 = v107
							v122 = v106
							v123 = v59
						case 2:
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 2))) = uint16(v108)
							v116 = int32(base.Ui32(v108) >> (uint(int32(16)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 2, 1))) = uint8(v116)
							v121 = v107
							v122 = v106
							v123 = v59
						case 3:
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = v108
							v121 = v107
							v122 = v106
							v123 = v59
						default:
							v121 = v107
							v122 = v106
							v123 = v59
						case 7:
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8))) = base.I64_extend_i32_u(v108)
							v121 = v107
							v122 = v106
							v123 = v59
						}
						v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+v126)), 0, 4))) = v121
						v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
						if v129 == int32(1) {
							v132 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v132)
							v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
							F_my_free(m, v134)
							mBase = m.M
							v136 = m.ExcPending
							if v136 != 0 {
								m.ExcPending = 0
								m.G0 = v11
								F__ZSt9terminatev(m)
								mBase = m.M
								v142 = m.ExcPending
								if v142 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v11 + int32(32)
								return v123
							}
						} else {
							m.G0 = v11 + int32(32)
							return v123
						}
					}
				}
			}
		} else {
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
			v59 = F__ZN13Field_longstr8compressEPcjPKcjjPjPK15charset_info_stm(m, l0, v55, v44, v56, l2, v42, v11+int32(28), l3, l2)
			mBase = m.M
			v60 = m.ExcPending
			if v60 != 0 {
				v64 = int32(m.ExcTag)
				v65 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v11
				v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
				if v68 == int32(1) {
					v71 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v71)
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
					F_my_free(m, v73)
					mBase = m.M
					v75 = m.ExcPending
					if v75 != 0 {
						m.ExcPending = 0
						m.G0 = v11
						F__ZSt9terminatev(m)
						mBase = m.M
						v83 = m.ExcPending
						if v83 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v64)
							m.ExcVals[0] = uint64(v65)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v64)
						m.ExcVals[0] = uint64(v65)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
				v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
				v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
				switch v109 - int32(1) {
				case 0:
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))) = uint8(v108)
					v121 = v107
					v122 = v106
					v123 = v59
				case 1:
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 2))) = uint16(v108)
					v121 = v107
					v122 = v106
					v123 = v59
				case 2:
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 2))) = uint16(v108)
					v116 = int32(base.Ui32(v108) >> (uint(int32(16)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 2, 1))) = uint8(v116)
					v121 = v107
					v122 = v106
					v123 = v59
				case 3:
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = v108
					v121 = v107
					v122 = v106
					v123 = v59
				default:
					v121 = v107
					v122 = v106
					v123 = v59
				case 7:
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8))) = base.I64_extend_i32_u(v108)
					v121 = v107
					v122 = v106
					v123 = v59
				}
				v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+v126)), 0, 4))) = v121
				v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
				if v129 == int32(1) {
					v132 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v132)
					v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
					F_my_free(m, v134)
					mBase = m.M
					v136 = m.ExcPending
					if v136 != 0 {
						m.ExcPending = 0
						m.G0 = v11
						F__ZSt9terminatev(m)
						mBase = m.M
						v142 = m.ExcPending
						if v142 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v11 + int32(32)
						return v123
					}
				} else {
					m.G0 = v11 + int32(32)
					return v123
				}
			}
		}
	} else {
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
		if base.Ui32(v23+v25) < base.Ui32(l1) {
			v34 = l2*v15 + int32(1)
			v42 = base.I32_wrap_i64(int64(-1)<<(uint(base.I64_extend_i32_u(v13<<(uint(int32(3))%32)))%64)) ^ int32(-1)
			if base.Ui32(v34) < base.Ui32(v42) {
				v44 = v34
			} else {
				v44 = v42
			}
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
			if v45 != 0 {
				v48 = base.B2i32(base.Ui32(v44) <= base.Ui32(v45))
			} else {
				v48 = int32(0)
			}
			if v48 == int32(0) {
				v53 = F__ZN13Binary_string10real_allocEm(m, l0+int32(156), v44)
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					v64 = int32(m.ExcTag)
					v65 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v11
					v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
					if v68 == int32(1) {
						v71 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v71)
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
						F_my_free(m, v73)
						mBase = m.M
						v75 = m.ExcPending
						if v75 != 0 {
							m.ExcPending = 0
							m.G0 = v11
							F__ZSt9terminatev(m)
							mBase = m.M
							v83 = m.ExcPending
							if v83 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v64)
								m.ExcVals[0] = uint64(v65)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v64)
							m.ExcVals[0] = uint64(v65)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					if v53 != 0 {
						v88 = int32(-1)
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v90 = int32(0)
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
						switch v91 - int32(1) {
						case 0:
							v94 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))) = uint8(v94)
							v121 = v90
							v122 = v89
							v123 = v88
						case 1:
							v96 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 2))) = uint16(v96)
							v121 = v90
							v122 = v89
							v123 = v88
						case 2:
							v98 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 2, 1))) = uint8(v98)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 2))) = uint16(v98)
							v121 = v90
							v122 = v89
							v123 = v88
						case 3:
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = int32(0)
							v121 = v90
							v122 = v89
							v123 = v88
						default:
							v121 = v90
							v122 = v89
							v123 = v88
						case 7:
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 8))) = int64(0)
							v121 = v90
							v122 = v89
							v123 = v88
						}
						v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+v126)), 0, 4))) = v121
						v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
						if v129 == int32(1) {
							v132 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v132)
							v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
							F_my_free(m, v134)
							mBase = m.M
							v136 = m.ExcPending
							if v136 != 0 {
								m.ExcPending = 0
								m.G0 = v11
								F__ZSt9terminatev(m)
								mBase = m.M
								v142 = m.ExcPending
								if v142 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v11 + int32(32)
								return v123
							}
						} else {
							m.G0 = v11 + int32(32)
							return v123
						}
					} else {
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
						v59 = F__ZN13Field_longstr8compressEPcjPKcjjPjPK15charset_info_stm(m, l0, v55, v44, v56, l2, v42, v11+int32(28), l3, l2)
						mBase = m.M
						v60 = m.ExcPending
						if v60 != 0 {
							v64 = int32(m.ExcTag)
							v65 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v11
							v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
							if v68 == int32(1) {
								v71 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v71)
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
								F_my_free(m, v73)
								mBase = m.M
								v75 = m.ExcPending
								if v75 != 0 {
									m.ExcPending = 0
									m.G0 = v11
									F__ZSt9terminatev(m)
									mBase = m.M
									v83 = m.ExcPending
									if v83 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v64)
										m.ExcVals[0] = uint64(v65)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v64)
									m.ExcVals[0] = uint64(v65)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
							switch v109 - int32(1) {
							case 0:
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))) = uint8(v108)
								v121 = v107
								v122 = v106
								v123 = v59
							case 1:
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 2))) = uint16(v108)
								v121 = v107
								v122 = v106
								v123 = v59
							case 2:
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 2))) = uint16(v108)
								v116 = int32(base.Ui32(v108) >> (uint(int32(16)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 2, 1))) = uint8(v116)
								v121 = v107
								v122 = v106
								v123 = v59
							case 3:
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = v108
								v121 = v107
								v122 = v106
								v123 = v59
							default:
								v121 = v107
								v122 = v106
								v123 = v59
							case 7:
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8))) = base.I64_extend_i32_u(v108)
								v121 = v107
								v122 = v106
								v123 = v59
							}
							v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+v126)), 0, 4))) = v121
							v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
							if v129 == int32(1) {
								v132 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v132)
								v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
								F_my_free(m, v134)
								mBase = m.M
								v136 = m.ExcPending
								if v136 != 0 {
									m.ExcPending = 0
									m.G0 = v11
									F__ZSt9terminatev(m)
									mBase = m.M
									v142 = m.ExcPending
									if v142 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v11 + int32(32)
									return v123
								}
							} else {
								m.G0 = v11 + int32(32)
								return v123
							}
						}
					}
				}
			} else {
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
				v59 = F__ZN13Field_longstr8compressEPcjPKcjjPjPK15charset_info_stm(m, l0, v55, v44, v56, l2, v42, v11+int32(28), l3, l2)
				mBase = m.M
				v60 = m.ExcPending
				if v60 != 0 {
					v64 = int32(m.ExcTag)
					v65 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v11
					v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
					if v68 == int32(1) {
						v71 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v71)
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
						F_my_free(m, v73)
						mBase = m.M
						v75 = m.ExcPending
						if v75 != 0 {
							m.ExcPending = 0
							m.G0 = v11
							F__ZSt9terminatev(m)
							mBase = m.M
							v83 = m.ExcPending
							if v83 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v64)
								m.ExcVals[0] = uint64(v65)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v64)
							m.ExcVals[0] = uint64(v65)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
					v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
					v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
					switch v109 - int32(1) {
					case 0:
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))) = uint8(v108)
						v121 = v107
						v122 = v106
						v123 = v59
					case 1:
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 2))) = uint16(v108)
						v121 = v107
						v122 = v106
						v123 = v59
					case 2:
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 2))) = uint16(v108)
						v116 = int32(base.Ui32(v108) >> (uint(int32(16)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 2, 1))) = uint8(v116)
						v121 = v107
						v122 = v106
						v123 = v59
					case 3:
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = v108
						v121 = v107
						v122 = v106
						v123 = v59
					default:
						v121 = v107
						v122 = v106
						v123 = v59
					case 7:
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8))) = base.I64_extend_i32_u(v108)
						v121 = v107
						v122 = v106
						v123 = v59
					}
					v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+v126)), 0, 4))) = v121
					v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
					if v129 == int32(1) {
						v132 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v132)
						v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
						F_my_free(m, v134)
						mBase = m.M
						v136 = m.ExcPending
						if v136 != 0 {
							m.ExcPending = 0
							m.G0 = v11
							F__ZSt9terminatev(m)
							mBase = m.M
							v142 = m.ExcPending
							if v142 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v11 + int32(32)
							return v123
						}
					} else {
						m.G0 = v11 + int32(32)
						return v123
					}
				}
			}
		} else {
			v30 = F__ZN13Binary_string4copyEPKcm(m, v11+int32(8), l1, l2)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				v64 = int32(m.ExcTag)
				v65 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v11
				v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
				if v68 == int32(1) {
					v71 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v71)
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
					F_my_free(m, v73)
					mBase = m.M
					v75 = m.ExcPending
					if v75 != 0 {
						m.ExcPending = 0
						m.G0 = v11
						F__ZSt9terminatev(m)
						mBase = m.M
						v83 = m.ExcPending
						if v83 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v64)
							m.ExcVals[0] = uint64(v65)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v64)
						m.ExcVals[0] = uint64(v65)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				if v30 != 0 {
					v88 = int32(-1)
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v90 = int32(0)
					v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
					switch v91 - int32(1) {
					case 0:
						v94 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))) = uint8(v94)
						v121 = v90
						v122 = v89
						v123 = v88
					case 1:
						v96 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 2))) = uint16(v96)
						v121 = v90
						v122 = v89
						v123 = v88
					case 2:
						v98 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 2, 1))) = uint8(v98)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 2))) = uint16(v98)
						v121 = v90
						v122 = v89
						v123 = v88
					case 3:
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = int32(0)
						v121 = v90
						v122 = v89
						v123 = v88
					default:
						v121 = v90
						v122 = v89
						v123 = v88
					case 7:
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 8))) = int64(0)
						v121 = v90
						v122 = v89
						v123 = v88
					}
					v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+v126)), 0, 4))) = v121
					v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
					if v129 == int32(1) {
						v132 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v132)
						v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
						F_my_free(m, v134)
						mBase = m.M
						v136 = m.ExcPending
						if v136 != 0 {
							m.ExcPending = 0
							m.G0 = v11
							F__ZSt9terminatev(m)
							mBase = m.M
							v142 = m.ExcPending
							if v142 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v11 + int32(32)
							return v123
						}
					} else {
						m.G0 = v11 + int32(32)
						return v123
					}
				} else {
					v34 = l2*v15 + int32(1)
					v42 = base.I32_wrap_i64(int64(-1)<<(uint(base.I64_extend_i32_u(v13<<(uint(int32(3))%32)))%64)) ^ int32(-1)
					if base.Ui32(v34) < base.Ui32(v42) {
						v44 = v34
					} else {
						v44 = v42
					}
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
					if v45 != 0 {
						v48 = base.B2i32(base.Ui32(v44) <= base.Ui32(v45))
					} else {
						v48 = int32(0)
					}
					if v48 == int32(0) {
						v53 = F__ZN13Binary_string10real_allocEm(m, l0+int32(156), v44)
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							v64 = int32(m.ExcTag)
							v65 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v11
							v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
							if v68 == int32(1) {
								v71 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v71)
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
								F_my_free(m, v73)
								mBase = m.M
								v75 = m.ExcPending
								if v75 != 0 {
									m.ExcPending = 0
									m.G0 = v11
									F__ZSt9terminatev(m)
									mBase = m.M
									v83 = m.ExcPending
									if v83 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v64)
										m.ExcVals[0] = uint64(v65)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v64)
									m.ExcVals[0] = uint64(v65)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							if v53 != 0 {
								v88 = int32(-1)
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v90 = int32(0)
								v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
								switch v91 - int32(1) {
								case 0:
									v94 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))) = uint8(v94)
									v121 = v90
									v122 = v89
									v123 = v88
								case 1:
									v96 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 2))) = uint16(v96)
									v121 = v90
									v122 = v89
									v123 = v88
								case 2:
									v98 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 2, 1))) = uint8(v98)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 2))) = uint16(v98)
									v121 = v90
									v122 = v89
									v123 = v88
								case 3:
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = int32(0)
									v121 = v90
									v122 = v89
									v123 = v88
								default:
									v121 = v90
									v122 = v89
									v123 = v88
								case 7:
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 8))) = int64(0)
									v121 = v90
									v122 = v89
									v123 = v88
								}
								v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+v126)), 0, 4))) = v121
								v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
								if v129 == int32(1) {
									v132 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v132)
									v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
									F_my_free(m, v134)
									mBase = m.M
									v136 = m.ExcPending
									if v136 != 0 {
										m.ExcPending = 0
										m.G0 = v11
										F__ZSt9terminatev(m)
										mBase = m.M
										v142 = m.ExcPending
										if v142 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v11 + int32(32)
										return v123
									}
								} else {
									m.G0 = v11 + int32(32)
									return v123
								}
							} else {
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
								v59 = F__ZN13Field_longstr8compressEPcjPKcjjPjPK15charset_info_stm(m, l0, v55, v44, v56, l2, v42, v11+int32(28), l3, l2)
								mBase = m.M
								v60 = m.ExcPending
								if v60 != 0 {
									v64 = int32(m.ExcTag)
									v65 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v11
									v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
									if v68 == int32(1) {
										v71 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v71)
										v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
										F_my_free(m, v73)
										mBase = m.M
										v75 = m.ExcPending
										if v75 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v83 = m.ExcPending
											if v83 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v64)
												m.ExcVals[0] = uint64(v65)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										{
											m.ExcTag = uint32(v64)
											m.ExcVals[0] = uint64(v65)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
									v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
									v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
									switch v109 - int32(1) {
									case 0:
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))) = uint8(v108)
										v121 = v107
										v122 = v106
										v123 = v59
									case 1:
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 2))) = uint16(v108)
										v121 = v107
										v122 = v106
										v123 = v59
									case 2:
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 2))) = uint16(v108)
										v116 = int32(base.Ui32(v108) >> (uint(int32(16)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 2, 1))) = uint8(v116)
										v121 = v107
										v122 = v106
										v123 = v59
									case 3:
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = v108
										v121 = v107
										v122 = v106
										v123 = v59
									default:
										v121 = v107
										v122 = v106
										v123 = v59
									case 7:
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8))) = base.I64_extend_i32_u(v108)
										v121 = v107
										v122 = v106
										v123 = v59
									}
									v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+v126)), 0, 4))) = v121
									v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
									if v129 == int32(1) {
										v132 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v132)
										v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
										F_my_free(m, v134)
										mBase = m.M
										v136 = m.ExcPending
										if v136 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v142 = m.ExcPending
											if v142 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v11 + int32(32)
											return v123
										}
									} else {
										m.G0 = v11 + int32(32)
										return v123
									}
								}
							}
						}
					} else {
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
						v59 = F__ZN13Field_longstr8compressEPcjPKcjjPjPK15charset_info_stm(m, l0, v55, v44, v56, l2, v42, v11+int32(28), l3, l2)
						mBase = m.M
						v60 = m.ExcPending
						if v60 != 0 {
							v64 = int32(m.ExcTag)
							v65 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v11
							v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
							if v68 == int32(1) {
								v71 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v71)
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
								F_my_free(m, v73)
								mBase = m.M
								v75 = m.ExcPending
								if v75 != 0 {
									m.ExcPending = 0
									m.G0 = v11
									F__ZSt9terminatev(m)
									mBase = m.M
									v83 = m.ExcPending
									if v83 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v64)
										m.ExcVals[0] = uint64(v65)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v64)
									m.ExcVals[0] = uint64(v65)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
							switch v109 - int32(1) {
							case 0:
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))) = uint8(v108)
								v121 = v107
								v122 = v106
								v123 = v59
							case 1:
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 2))) = uint16(v108)
								v121 = v107
								v122 = v106
								v123 = v59
							case 2:
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 2))) = uint16(v108)
								v116 = int32(base.Ui32(v108) >> (uint(int32(16)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 2, 1))) = uint8(v116)
								v121 = v107
								v122 = v106
								v123 = v59
							case 3:
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = v108
								v121 = v107
								v122 = v106
								v123 = v59
							default:
								v121 = v107
								v122 = v106
								v123 = v59
							case 7:
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8))) = base.I64_extend_i32_u(v108)
								v121 = v107
								v122 = v106
								v123 = v59
							}
							v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+v126)), 0, 4))) = v121
							v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
							if v129 == int32(1) {
								v132 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v132)
								v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
								F_my_free(m, v134)
								mBase = m.M
								v136 = m.ExcPending
								if v136 != 0 {
									m.ExcPending = 0
									m.G0 = v11
									F__ZSt9terminatev(m)
									mBase = m.M
									v142 = m.ExcPending
									if v142 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v11 + int32(32)
									return v123
								}
							} else {
								m.G0 = v11 + int32(32)
								return v123
							}
						}
					}
				}
			}
		}
	}
}
