package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL13do_execute_spP3THDP7sp_head(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v26 int64
	_ = v26
	var v27 int32
	_ = v27
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v54 int64
	_ = v54
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v76 int64
	_ = v76
	var v78 int64
	_ = v78
	var v81 int64
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int64
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	v6 = m.G0
	v8 = v6 - int32(560)
	m.G0 = v8
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 1))))
	if v10&int32(8) == int32(0) {
		v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2088, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2088, 8))) = int64(-1)
		v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4))) = v57 | int32(8)
		v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 3112, 4))) = int32(0)
		v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
		v67 = F__ZN7sp_head17execute_procedureEP3THDP4ListI4ItemE(m, l1, l0, v64+int32(2668))
		mBase = m.M
		v68 = m.ExcPending
		if v68 != 0 {
			return int32(0)
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2088, 8))) = v54
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4))) = v70 & (v57 | int32(-9))
			if v67 != 0 {
				v131 = int32(1)
			} else {
				v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10256, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10064, 8))) = v76
				v78 = int64(0)
				if v78 < v76 {
					v81 = v76
				} else {
					v81 = v78
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10256, 8))) = v81
				v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
				v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4)))
				if v84 == int32(0) {
					v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 556, 4)))
					switch v95 - int32(3) {
					case 0:
						v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 688, 4)))
						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 60, 4)))
						v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 536, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 536, 8))) = v100 + v76
						v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 552, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 552, 4))) = v99 + v103
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 544, 8))) = int64(0)
						v125 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(18))), 0, 1))) = uint8(v125)
					default:
						v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 688, 4)))
						v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 60, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 552, 4))) = v107
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 536, 8))) = v76
						v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 564, 1))))
						if v112 != 0 {
							v113 = int32(3)
						} else {
							v113 = int32(1)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 556, 4))) = v113
						if v112 == int32(0) {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 560, 4))) = int32(3)
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 544, 8))) = int64(0)
						v125 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(18))), 0, 1))) = uint8(v125)
					case 2, 3:
					}
					v131 = int32(0)
				} else {
					v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 564, 1))))
					if v87 == int32(0) {
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 556, 4)))
						switch v95 - int32(3) {
						case 0:
							v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 688, 4)))
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 60, 4)))
							v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 536, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 536, 8))) = v100 + v76
							v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 552, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 552, 4))) = v99 + v103
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 544, 8))) = int64(0)
							v125 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(18))), 0, 1))) = uint8(v125)
						default:
							v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 688, 4)))
							v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 60, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 552, 4))) = v107
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 536, 8))) = v76
							v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 564, 1))))
							if v112 != 0 {
								v113 = int32(3)
							} else {
								v113 = int32(1)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 556, 4))) = v113
							if v112 == int32(0) {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 560, 4))) = int32(3)
							}
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 544, 8))) = int64(0)
							v125 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(18))), 0, 1))) = uint8(v125)
						case 2, 3:
						}
						v131 = int32(0)
					} else {
						v131 = int32(0)
					}
				}
			}
			m.G0 = v8 + int32(560)
			return v131
		}
	} else {
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7194, 1))))
		if v15&int32(2) != 0 {
			v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2088, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2088, 8))) = int64(-1)
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4))) = v57 | int32(8)
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 3112, 4))) = int32(0)
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
			v67 = F__ZN7sp_head17execute_procedureEP3THDP4ListI4ItemE(m, l1, l0, v64+int32(2668))
			mBase = m.M
			v68 = m.ExcPending
			if v68 != 0 {
				return int32(0)
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2088, 8))) = v54
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4))) = v70 & (v57 | int32(-9))
				if v67 != 0 {
					v131 = int32(1)
				} else {
					v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10256, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10064, 8))) = v76
					v78 = int64(0)
					if v78 < v76 {
						v81 = v76
					} else {
						v81 = v78
					}
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10256, 8))) = v81
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4)))
					if v84 == int32(0) {
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 556, 4)))
						switch v95 - int32(3) {
						case 0:
							v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 688, 4)))
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 60, 4)))
							v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 536, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 536, 8))) = v100 + v76
							v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 552, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 552, 4))) = v99 + v103
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 544, 8))) = int64(0)
							v125 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(18))), 0, 1))) = uint8(v125)
						default:
							v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 688, 4)))
							v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 60, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 552, 4))) = v107
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 536, 8))) = v76
							v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 564, 1))))
							if v112 != 0 {
								v113 = int32(3)
							} else {
								v113 = int32(1)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 556, 4))) = v113
							if v112 == int32(0) {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 560, 4))) = int32(3)
							}
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 544, 8))) = int64(0)
							v125 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(18))), 0, 1))) = uint8(v125)
						case 2, 3:
						}
						v131 = int32(0)
					} else {
						v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 564, 1))))
						if v87 == int32(0) {
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 556, 4)))
							switch v95 - int32(3) {
							case 0:
								v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 688, 4)))
								v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 60, 4)))
								v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 536, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 536, 8))) = v100 + v76
								v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 552, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 552, 4))) = v99 + v103
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 544, 8))) = int64(0)
								v125 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(18))), 0, 1))) = uint8(v125)
							default:
								v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 688, 4)))
								v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 60, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 552, 4))) = v107
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 536, 8))) = v76
								v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 564, 1))))
								if v112 != 0 {
									v113 = int32(3)
								} else {
									v113 = int32(1)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 556, 4))) = v113
								if v112 == int32(0) {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 560, 4))) = int32(3)
								}
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 544, 8))) = int64(0)
								v125 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(18))), 0, 1))) = uint8(v125)
							case 2, 3:
							}
							v131 = int32(0)
						} else {
							v131 = int32(0)
						}
					}
				}
				m.G0 = v8 + int32(560)
				return v131
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = int32(16435020)
			v20 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 44, 1))) = uint8(v20)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 556, 4))) = l1 + int32(20)
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
			if v25 != 0 {
				v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 8)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = v27
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = int32(46)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v25
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 8))) = base.I64_rotl(v26, int64(32))
				v36 = v8 + int32(44)
				v41 = F_my_snprintf(m, v36, int32(512), int32(8505050), v8+int32(16))
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					return int32(0)
				} else {
					v46 = v36
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v46
					F_my_error(m, int32(1312), int32(0), v8)
					mBase = m.M
					v52 = m.ExcPending
					if v52 != 0 {
						return int32(0)
					} else {
						v131 = int32(1)
						m.G0 = v8 + int32(560)
						return v131
					}
				}
			} else {
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
				v46 = v45
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v46
				F_my_error(m, int32(1312), int32(0), v8)
				mBase = m.M
				v52 = m.ExcPending
				if v52 != 0 {
					return int32(0)
				} else {
					v131 = int32(1)
					m.G0 = v8 + int32(560)
					return v131
				}
			}
		}
	}
}
func F__ZL13do_varstring1PK10Copy_field(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v6 = v4 - int32(1)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 1))))
	if base.Ui32(v6) < base.Ui32(v8) {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 10364, 4)))
		if v13 < int32(2) {
			v24 = v6
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))) = uint8(v24)
			if v24 != 0 {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v28 = int32(1)
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				base.MemoryCopy(m, v27+v28, v30+v28, v24)
			} else {
			}
			return
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			if v16 == int32(0) {
				v24 = v6
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))) = uint8(v24)
				if v24 != 0 {
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v28 = int32(1)
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					base.MemoryCopy(m, v27+v28, v30+v28, v24)
				} else {
				}
				return
			} else {
				F__ZNK5Field11set_warningEN21Sql_state_errno_level18enum_warning_levelEjim(m, v16, int32(1265), int32(0))
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					return
				} else {
					v24 = v6
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))) = uint8(v24)
					if v24 != 0 {
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v28 = int32(1)
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						base.MemoryCopy(m, v27+v28, v30+v28, v24)
					} else {
					}
					return
				}
			}
		}
	} else {
		v24 = v8
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))) = uint8(v24)
		if v24 != 0 {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v28 = int32(1)
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			base.MemoryCopy(m, v27+v28, v30+v28, v24)
		} else {
		}
		return
	}
}
func F__ZL13hash_passwordPKcmPcPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v139, v139__h uint64
	_, _ = v139, v139__h
	var v140 int32
	_ = v140
	var v148, v148__h uint64
	_, _ = v148, v148__h
	var v151 int32
	_ = v151
	var v152, v152__h uint64
	_, _ = v152, v152__h
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174, v174__h uint64
	_, _ = v174, v174__h
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v240 int32
	_ = v240
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v307 int32
	_ = v307
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v333 int64
	_ = v333
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v366 int32
	_ = v366
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v408 int32
	_ = v408
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v444 int32
	_ = v444
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v470 int32
	_ = v470
	var v472 int32
	_ = v472
	var v475 int32
	_ = v475
	var v481 int32
	_ = v481
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v503 int32
	_ = v503
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v519 int32
	_ = v519
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v536 int32
	_ = v536
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v552 int32
	_ = v552
	var v554 int32
	_ = v554
	var v556 int32
	_ = v556
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v567 int32
	_ = v567
	var v573 int32
	_ = v573
	var v575 int32
	_ = v575
	var v577 int32
	_ = v577
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v592 int32
	_ = v592
	var v595 int32
	_ = v595
	var v605 int32
	_ = v605
	var v608 int32
	_ = v608
	var v614 int32
	_ = v614
	var v621 int32
	_ = v621
	v8 = m.G0
	v10 = v8 - int32(768)
	m.G0 = v10
	v12 = int32(80)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 100, 2))) = uint16(v12)
	v15 = v10 + int32(102)
	v17 = F_my_random_bytes(m, v15, int32(18))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 101, 1))))
		v26 = F_wolfSSL_EVP_get_digestbyname(m, int32(8816124))
		mBase = m.M
		if l0 == int32(0) {
			v39 = int32(8951523)
			v40 = int32(0)
		} else {
			if l1 != int32(-1) {
				v39 = l0
				v40 = l1
			} else {
				v38 = F_strlen(m, l0)
				mBase = m.M
				v39 = l0
				v40 = v38
			}
		}
		v41 = F_EvpMd2MacType(m, v26)
		mBase = m.M
		v42 = F_wc_PBKDF2(m, v10-int32(-64), v39, v40, v15, int32(18), int32(1024)<<(uint(v23)%32), int32(32), v41)
		mBase = m.M
		if base.B2i32(v42 == int32(0)) == int32(0) {
			v47 = F_wc_GetErrorNodeErr(m)
			mBase = m.M
			v48 = m.ExcPending
			if v48 != 0 {
				return int32(0)
			} else {
				v50 = v10 + int32(256)
				v53 = m.G0
				v55 = v53 - int32(80)
				m.G0 = v55
				if v50 != 0 {
					v60 = v50
				} else {
					v60 = int32(18995712)
				}
				F_SetErrorString(m, v47, v60)
				mBase = m.M
				m.G0 = v55 + int32(80)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v10 + int32(256)
				F_my_printf_error(m, v47, int32(8516901), int32(128), v10)
				mBase = m.M
				v81 = m.ExcPending
				if v81 != 0 {
					return int32(0)
				} else {
					v621 = int32(1)
					m.G0 = v10 + int32(768)
					return v621
				}
			}
		} else {
			v83 = v10 + int32(152)
			if v83 == int32(0) {
				v91 = int32(-173)
			} else {
				v87 = int32(0)
				base.MemoryFill(m, v83, v87, int32(104))
				v91 = v87
			}
			if v91 == int32(0) {
				v134 = v10 - int32(-64)
				v137 = v10 + int32(152)
				v139, v139__h = 0x0, 0x0
				v140 = int32(-173)
				if v134 == int32(0) {
					v182 = v140
				} else {
					if v137 == int32(0) {
						v182 = v140
					} else {
						v151 = int32(0)
						base.Simd_p_fx237(m, v134, v137)
						v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 96, 1))))
						v157 = v155 | int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 96, 1))) = uint8(v157)
						if v155&int32(2) == v151 {
							v182 = v151
						} else {
							v164 = F_wc_ed25519_check_key(m, v137)
							mBase = m.M
							if v164 == int32(0) {
								v182 = v151
							} else {
								v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 96, 1))))
								v169 = v167 & int32(254)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 96, 1))) = uint8(v169)
								v171 = base.AtomicFence(m)
								v173 = v10 + int32(184)
								v174, v174__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v173, int32(16), v174, v174__h)
								base.Simd_p_v128_store(m, v173, int32(0), v139, v139__h)
								v179 = base.AtomicFence(m)
								v182 = v164
							}
						}
					}
				}
				v184 = v10 + int32(120)
				if v182 != 0 {
					v185 = F_wc_GetErrorNodeErr(m)
					mBase = m.M
					v186 = m.ExcPending
					if v186 != 0 {
						v332 = int32(m.ExcTag)
						v333 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v337 = v10 + int32(152)
						if v337 != 0 {
							v340 = base.AtomicFence(m)
							v342 = v337 & int32(3)
							if v342 == int32(0) {
								base.MemoryFill(m, v337, int32(0), int32(104))
							} else {
								v349 = int32(4) - v342
								if v349 != 0 {
									base.MemoryFill(m, v337, int32(0), v349)
								} else {
								}
								v352 = v337 + v349
								v353 = int32(0)
								base.MemoryFill(m, v352, v353, int32(100))
								if v342 == v353 {
								} else {
									if v342 == int32(0) {
									} else {
										base.MemoryFill(m, v352+int32(100), int32(0), v342)
									}
								}
							}
							v366 = base.AtomicFence(m)
						} else {
						}
						{
							m.ExcTag = uint32(v332)
							m.ExcVals[0] = uint64(v333)
							m.ExcPending = 1
						}
						return int32(0)
					} else {
						v188 = v10 + int32(256)
						v191 = m.G0
						v193 = v191 - int32(80)
						m.G0 = v193
						if v188 != 0 {
							v198 = v188
						} else {
							v198 = int32(18995712)
						}
						F_SetErrorString(m, v185, v198)
						mBase = m.M
						m.G0 = v193 + int32(80)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = v10 + int32(256)
						F_my_printf_error(m, v185, int32(8516901), int32(128), v10+int32(32))
						mBase = m.M
						v221 = m.ExcPending
						if v221 != 0 {
							v332 = int32(m.ExcTag)
							v333 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v337 = v10 + int32(152)
							if v337 != 0 {
								v340 = base.AtomicFence(m)
								v342 = v337 & int32(3)
								if v342 == int32(0) {
									base.MemoryFill(m, v337, int32(0), int32(104))
								} else {
									v349 = int32(4) - v342
									if v349 != 0 {
										base.MemoryFill(m, v337, int32(0), v349)
									} else {
									}
									v352 = v337 + v349
									v353 = int32(0)
									base.MemoryFill(m, v352, v353, int32(100))
									if v342 == v353 {
									} else {
										if v342 == int32(0) {
										} else {
											base.MemoryFill(m, v352+int32(100), int32(0), v342)
										}
									}
								}
								v366 = base.AtomicFence(m)
							} else {
							}
							{
								m.ExcTag = uint32(v332)
								m.ExcVals[0] = uint64(v333)
								m.ExcPending = 1
							}
							return int32(0)
						} else {
							v377 = int32(0)
							v379 = v10 + int32(152)
							if v379 != 0 {
								v382 = base.AtomicFence(m)
								v384 = v379 & int32(3)
								if v384 == int32(0) {
									base.MemoryFill(m, v379, int32(0), int32(104))
								} else {
									v391 = int32(4) - v384
									if v391 != 0 {
										base.MemoryFill(m, v379, int32(0), v391)
									} else {
									}
									v394 = v379 + v391
									v395 = int32(0)
									base.MemoryFill(m, v394, v395, int32(100))
									if v384 == v395 {
									} else {
										if v384 == int32(0) {
										} else {
											base.MemoryFill(m, v394+int32(100), int32(0), v384)
										}
									}
								}
								v408 = base.AtomicFence(m)
							} else {
							}
							if v377 == int32(0) {
								v621 = int32(1)
							} else {
								v418 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 100, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v418)
								v420 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 101, 1))))
								v422 = v420 + int32(48)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v422)
								v424 = int32(18)
								v427 = int32(0)
								v436 = l2 + int32(3)
								v438 = v427
								v440 = v427
								for {
									if v440 == int32(76) {
										v444 = int32(10)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 0, 1))) = uint8(v444)
										v449 = v436 + int32(1)
										v450 = int32(0)
									} else {
										v449 = v436
										v450 = v440
									}
									v451 = v15 + v438
									v452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 0, 1))))
									v454 = v452 << (uint(int32(8)) % 32)
									if base.Ui32(v438+int32(1)) < base.Ui32(v424) {
										v460 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451+int32(1))), 0, 1))))
										v462 = v454 | v460
									} else {
										v462 = v454
									}
									v464 = v462 << (uint(int32(8)) % 32)
									if base.Ui32(v438+int32(2)) < base.Ui32(v424) {
										v470 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451+int32(2))), 0, 1))))
										v472 = v464 | v470
									} else {
										v472 = v464
									}
									v475 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v472)>>(uint(int32(18))%32)))), 16004816, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 1))) = uint8(v475)
									v481 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v472)>>(uint(int32(12))%32))&int32(63))), 16004816, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 1, 1))) = uint8(v481)
									v483 = int32(61)
									v485 = v438 + int32(3)
									if base.Ui32(v485) <= base.Ui32(int32(19)) {
										v491 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v472)>>(uint(int32(6))%32))&int32(63))), 16004816, 1))))
										v492 = v491
									} else {
										v492 = v483
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 2, 1))) = uint8(v492)
									if base.Ui32(v485) <= base.Ui32(v424) {
										v497 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472&int32(63))), 16004816, 1))))
										v498 = v497
									} else {
										v498 = v483
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 3, 1))) = uint8(v498)
									v500 = int32(4)
									v503 = v449 + v500
									if base.Ui32(v485) < base.Ui32(v424) {
										v436 = v503
										v438 = v485
										v440 = v450 + v500
										continue
									} else {
										break
									}
									break
								}
								v513 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 0, 1))) = uint8(v513)
								v516 = int32(32)
								v519 = int32(0)
								v528 = l2 + int32(28)
								v530 = v519
								v532 = v519
								for {
									if v532 == int32(76) {
										v536 = int32(10)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 0, 1))) = uint8(v536)
										v541 = v528 + int32(1)
										v542 = int32(0)
									} else {
										v541 = v528
										v542 = v532
									}
									v543 = v184 + v530
									v544 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 1))))
									v546 = v544 << (uint(int32(8)) % 32)
									if base.Ui32(v530+int32(1)) < base.Ui32(v516) {
										v552 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543+int32(1))), 0, 1))))
										v554 = v546 | v552
									} else {
										v554 = v546
									}
									v556 = v554 << (uint(int32(8)) % 32)
									if base.Ui32(v530+int32(2)) < base.Ui32(v516) {
										v562 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543+int32(2))), 0, 1))))
										v564 = v556 | v562
									} else {
										v564 = v556
									}
									v567 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v564)>>(uint(int32(18))%32)))), 16004816, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 0, 1))) = uint8(v567)
									v573 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v564)>>(uint(int32(12))%32))&int32(63))), 16004816, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 1, 1))) = uint8(v573)
									v575 = int32(61)
									v577 = v530 + int32(3)
									if base.Ui32(v577) <= base.Ui32(int32(33)) {
										v583 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v564)>>(uint(int32(6))%32))&int32(63))), 16004816, 1))))
										v584 = v583
									} else {
										v584 = v575
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 2, 1))) = uint8(v584)
									if base.Ui32(v577) <= base.Ui32(v516) {
										v589 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564&int32(63))), 16004816, 1))))
										v590 = v589
									} else {
										v590 = v575
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 3, 1))) = uint8(v590)
									v592 = int32(4)
									v595 = v541 + v592
									if base.Ui32(v577) < base.Ui32(v516) {
										v528 = v595
										v530 = v577
										v532 = v542 + v592
										continue
									} else {
										break
									}
									break
								}
								v605 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 0, 1))) = uint8(v605)
								v608 = int32(58)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v608)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 27, 1))) = uint8(v608)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(71)
								v614 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 71, 1))) = uint8(v614)
								v621 = v614
							}
							m.G0 = v10 + int32(768)
							return v621
						}
					}
				} else {
					v224 = v10 + int32(152)
					v228 = m.G0
					v230 = v228 - int32(288)
					m.G0 = v230
					v232 = int32(-173)
					if v224 == int32(0) {
						v288 = v232
					} else {
						if v184 == int32(0) {
							v288 = v232
						} else {
							v240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 96, 1))))
							if v240&int32(1) == int32(0) {
								v288 = int32(-216)
							} else {
								v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(252))), 0, 4)))
								v251 = F_wc_InitSha512_ex(m, v230-int32(-64), v249, int32(-2))
								mBase = m.M
								if v251 != 0 {
									v288 = v251
								} else {
									v257 = F_wc_Sha512Update(m, v230-int32(-64), v10+int32(184), int32(32))
									mBase = m.M
									if v257 != 0 {
										F_wc_Sha512Free(m, v230-int32(-64))
										mBase = m.M
										v288 = v257
									} else {
										v262 = v230 - int32(-64)
										v263 = F_wc_Sha512Final(m, v262, v230)
										mBase = m.M
										F_wc_Sha512Free(m, v262)
										mBase = m.M
										if v263 != 0 {
											v288 = v263
										} else {
											v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 1))))
											v269 = v267 & int32(248)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 1))) = uint8(v269)
											v271 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 31, 1))))
											v275 = v271&int32(63) | int32(64)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 31, 1))) = uint8(v275)
											v278 = v230 - int32(-64)
											F_ge_scalarmult_base(m, v278, v230)
											mBase = m.M
											F_ge_tobytes(m, v184, v278)
											mBase = m.M
											v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 96, 1))))
											v285 = v283 | int32(2)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 96, 1))) = uint8(v285)
											v288 = int32(0)
										}
									}
								}
							}
						}
					}
					m.G0 = v230 + int32(288)
					if v288 == int32(0) {
						v377 = int32(1)
						v379 = v10 + int32(152)
						if v379 != 0 {
							v382 = base.AtomicFence(m)
							v384 = v379 & int32(3)
							if v384 == int32(0) {
								base.MemoryFill(m, v379, int32(0), int32(104))
							} else {
								v391 = int32(4) - v384
								if v391 != 0 {
									base.MemoryFill(m, v379, int32(0), v391)
								} else {
								}
								v394 = v379 + v391
								v395 = int32(0)
								base.MemoryFill(m, v394, v395, int32(100))
								if v384 == v395 {
								} else {
									if v384 == int32(0) {
									} else {
										base.MemoryFill(m, v394+int32(100), int32(0), v384)
									}
								}
							}
							v408 = base.AtomicFence(m)
						} else {
						}
						if v377 == int32(0) {
							v621 = int32(1)
						} else {
							v418 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 100, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v418)
							v420 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 101, 1))))
							v422 = v420 + int32(48)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v422)
							v424 = int32(18)
							v427 = int32(0)
							v436 = l2 + int32(3)
							v438 = v427
							v440 = v427
							for {
								if v440 == int32(76) {
									v444 = int32(10)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 0, 1))) = uint8(v444)
									v449 = v436 + int32(1)
									v450 = int32(0)
								} else {
									v449 = v436
									v450 = v440
								}
								v451 = v15 + v438
								v452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 0, 1))))
								v454 = v452 << (uint(int32(8)) % 32)
								if base.Ui32(v438+int32(1)) < base.Ui32(v424) {
									v460 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451+int32(1))), 0, 1))))
									v462 = v454 | v460
								} else {
									v462 = v454
								}
								v464 = v462 << (uint(int32(8)) % 32)
								if base.Ui32(v438+int32(2)) < base.Ui32(v424) {
									v470 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451+int32(2))), 0, 1))))
									v472 = v464 | v470
								} else {
									v472 = v464
								}
								v475 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v472)>>(uint(int32(18))%32)))), 16004816, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 1))) = uint8(v475)
								v481 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v472)>>(uint(int32(12))%32))&int32(63))), 16004816, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 1, 1))) = uint8(v481)
								v483 = int32(61)
								v485 = v438 + int32(3)
								if base.Ui32(v485) <= base.Ui32(int32(19)) {
									v491 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v472)>>(uint(int32(6))%32))&int32(63))), 16004816, 1))))
									v492 = v491
								} else {
									v492 = v483
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 2, 1))) = uint8(v492)
								if base.Ui32(v485) <= base.Ui32(v424) {
									v497 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472&int32(63))), 16004816, 1))))
									v498 = v497
								} else {
									v498 = v483
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 3, 1))) = uint8(v498)
								v500 = int32(4)
								v503 = v449 + v500
								if base.Ui32(v485) < base.Ui32(v424) {
									v436 = v503
									v438 = v485
									v440 = v450 + v500
									continue
								} else {
									break
								}
								break
							}
							v513 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 0, 1))) = uint8(v513)
							v516 = int32(32)
							v519 = int32(0)
							v528 = l2 + int32(28)
							v530 = v519
							v532 = v519
							for {
								if v532 == int32(76) {
									v536 = int32(10)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 0, 1))) = uint8(v536)
									v541 = v528 + int32(1)
									v542 = int32(0)
								} else {
									v541 = v528
									v542 = v532
								}
								v543 = v184 + v530
								v544 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 1))))
								v546 = v544 << (uint(int32(8)) % 32)
								if base.Ui32(v530+int32(1)) < base.Ui32(v516) {
									v552 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543+int32(1))), 0, 1))))
									v554 = v546 | v552
								} else {
									v554 = v546
								}
								v556 = v554 << (uint(int32(8)) % 32)
								if base.Ui32(v530+int32(2)) < base.Ui32(v516) {
									v562 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543+int32(2))), 0, 1))))
									v564 = v556 | v562
								} else {
									v564 = v556
								}
								v567 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v564)>>(uint(int32(18))%32)))), 16004816, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 0, 1))) = uint8(v567)
								v573 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v564)>>(uint(int32(12))%32))&int32(63))), 16004816, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 1, 1))) = uint8(v573)
								v575 = int32(61)
								v577 = v530 + int32(3)
								if base.Ui32(v577) <= base.Ui32(int32(33)) {
									v583 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v564)>>(uint(int32(6))%32))&int32(63))), 16004816, 1))))
									v584 = v583
								} else {
									v584 = v575
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 2, 1))) = uint8(v584)
								if base.Ui32(v577) <= base.Ui32(v516) {
									v589 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564&int32(63))), 16004816, 1))))
									v590 = v589
								} else {
									v590 = v575
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 3, 1))) = uint8(v590)
								v592 = int32(4)
								v595 = v541 + v592
								if base.Ui32(v577) < base.Ui32(v516) {
									v528 = v595
									v530 = v577
									v532 = v542 + v592
									continue
								} else {
									break
								}
								break
							}
							v605 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 0, 1))) = uint8(v605)
							v608 = int32(58)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v608)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 27, 1))) = uint8(v608)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(71)
							v614 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 71, 1))) = uint8(v614)
							v621 = v614
						}
						m.G0 = v10 + int32(768)
						return v621
					} else {
						v294 = F_wc_GetErrorNodeErr(m)
						mBase = m.M
						v295 = m.ExcPending
						if v295 != 0 {
							v332 = int32(m.ExcTag)
							v333 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v337 = v10 + int32(152)
							if v337 != 0 {
								v340 = base.AtomicFence(m)
								v342 = v337 & int32(3)
								if v342 == int32(0) {
									base.MemoryFill(m, v337, int32(0), int32(104))
								} else {
									v349 = int32(4) - v342
									if v349 != 0 {
										base.MemoryFill(m, v337, int32(0), v349)
									} else {
									}
									v352 = v337 + v349
									v353 = int32(0)
									base.MemoryFill(m, v352, v353, int32(100))
									if v342 == v353 {
									} else {
										if v342 == int32(0) {
										} else {
											base.MemoryFill(m, v352+int32(100), int32(0), v342)
										}
									}
								}
								v366 = base.AtomicFence(m)
							} else {
							}
							{
								m.ExcTag = uint32(v332)
								m.ExcVals[0] = uint64(v333)
								m.ExcPending = 1
							}
							return int32(0)
						} else {
							v297 = v10 + int32(256)
							v300 = m.G0
							v302 = v300 - int32(80)
							m.G0 = v302
							if v297 != 0 {
								v307 = v297
							} else {
								v307 = int32(18995712)
							}
							F_SetErrorString(m, v294, v307)
							mBase = m.M
							m.G0 = v302 + int32(80)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v10 + int32(256)
							F_my_printf_error(m, v294, int32(8516901), int32(128), v10+int32(16))
							mBase = m.M
							v330 = m.ExcPending
							if v330 != 0 {
								v332 = int32(m.ExcTag)
								v333 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v337 = v10 + int32(152)
								if v337 != 0 {
									v340 = base.AtomicFence(m)
									v342 = v337 & int32(3)
									if v342 == int32(0) {
										base.MemoryFill(m, v337, int32(0), int32(104))
									} else {
										v349 = int32(4) - v342
										if v349 != 0 {
											base.MemoryFill(m, v337, int32(0), v349)
										} else {
										}
										v352 = v337 + v349
										v353 = int32(0)
										base.MemoryFill(m, v352, v353, int32(100))
										if v342 == v353 {
										} else {
											if v342 == int32(0) {
											} else {
												base.MemoryFill(m, v352+int32(100), int32(0), v342)
											}
										}
									}
									v366 = base.AtomicFence(m)
								} else {
								}
								{
									m.ExcTag = uint32(v332)
									m.ExcVals[0] = uint64(v333)
									m.ExcPending = 1
								}
								return int32(0)
							} else {
								v377 = int32(0)
								v379 = v10 + int32(152)
								if v379 != 0 {
									v382 = base.AtomicFence(m)
									v384 = v379 & int32(3)
									if v384 == int32(0) {
										base.MemoryFill(m, v379, int32(0), int32(104))
									} else {
										v391 = int32(4) - v384
										if v391 != 0 {
											base.MemoryFill(m, v379, int32(0), v391)
										} else {
										}
										v394 = v379 + v391
										v395 = int32(0)
										base.MemoryFill(m, v394, v395, int32(100))
										if v384 == v395 {
										} else {
											if v384 == int32(0) {
											} else {
												base.MemoryFill(m, v394+int32(100), int32(0), v384)
											}
										}
									}
									v408 = base.AtomicFence(m)
								} else {
								}
								if v377 == int32(0) {
									v621 = int32(1)
								} else {
									v418 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 100, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v418)
									v420 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 101, 1))))
									v422 = v420 + int32(48)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v422)
									v424 = int32(18)
									v427 = int32(0)
									v436 = l2 + int32(3)
									v438 = v427
									v440 = v427
									for {
										if v440 == int32(76) {
											v444 = int32(10)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 0, 1))) = uint8(v444)
											v449 = v436 + int32(1)
											v450 = int32(0)
										} else {
											v449 = v436
											v450 = v440
										}
										v451 = v15 + v438
										v452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 0, 1))))
										v454 = v452 << (uint(int32(8)) % 32)
										if base.Ui32(v438+int32(1)) < base.Ui32(v424) {
											v460 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451+int32(1))), 0, 1))))
											v462 = v454 | v460
										} else {
											v462 = v454
										}
										v464 = v462 << (uint(int32(8)) % 32)
										if base.Ui32(v438+int32(2)) < base.Ui32(v424) {
											v470 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451+int32(2))), 0, 1))))
											v472 = v464 | v470
										} else {
											v472 = v464
										}
										v475 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v472)>>(uint(int32(18))%32)))), 16004816, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 1))) = uint8(v475)
										v481 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v472)>>(uint(int32(12))%32))&int32(63))), 16004816, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 1, 1))) = uint8(v481)
										v483 = int32(61)
										v485 = v438 + int32(3)
										if base.Ui32(v485) <= base.Ui32(int32(19)) {
											v491 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v472)>>(uint(int32(6))%32))&int32(63))), 16004816, 1))))
											v492 = v491
										} else {
											v492 = v483
										}
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 2, 1))) = uint8(v492)
										if base.Ui32(v485) <= base.Ui32(v424) {
											v497 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472&int32(63))), 16004816, 1))))
											v498 = v497
										} else {
											v498 = v483
										}
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 3, 1))) = uint8(v498)
										v500 = int32(4)
										v503 = v449 + v500
										if base.Ui32(v485) < base.Ui32(v424) {
											v436 = v503
											v438 = v485
											v440 = v450 + v500
											continue
										} else {
											break
										}
										break
									}
									v513 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 0, 1))) = uint8(v513)
									v516 = int32(32)
									v519 = int32(0)
									v528 = l2 + int32(28)
									v530 = v519
									v532 = v519
									for {
										if v532 == int32(76) {
											v536 = int32(10)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 0, 1))) = uint8(v536)
											v541 = v528 + int32(1)
											v542 = int32(0)
										} else {
											v541 = v528
											v542 = v532
										}
										v543 = v184 + v530
										v544 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 1))))
										v546 = v544 << (uint(int32(8)) % 32)
										if base.Ui32(v530+int32(1)) < base.Ui32(v516) {
											v552 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543+int32(1))), 0, 1))))
											v554 = v546 | v552
										} else {
											v554 = v546
										}
										v556 = v554 << (uint(int32(8)) % 32)
										if base.Ui32(v530+int32(2)) < base.Ui32(v516) {
											v562 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543+int32(2))), 0, 1))))
											v564 = v556 | v562
										} else {
											v564 = v556
										}
										v567 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v564)>>(uint(int32(18))%32)))), 16004816, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 0, 1))) = uint8(v567)
										v573 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v564)>>(uint(int32(12))%32))&int32(63))), 16004816, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 1, 1))) = uint8(v573)
										v575 = int32(61)
										v577 = v530 + int32(3)
										if base.Ui32(v577) <= base.Ui32(int32(33)) {
											v583 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v564)>>(uint(int32(6))%32))&int32(63))), 16004816, 1))))
											v584 = v583
										} else {
											v584 = v575
										}
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 2, 1))) = uint8(v584)
										if base.Ui32(v577) <= base.Ui32(v516) {
											v589 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564&int32(63))), 16004816, 1))))
											v590 = v589
										} else {
											v590 = v575
										}
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 3, 1))) = uint8(v590)
										v592 = int32(4)
										v595 = v541 + v592
										if base.Ui32(v577) < base.Ui32(v516) {
											v528 = v595
											v530 = v577
											v532 = v542 + v592
											continue
										} else {
											break
										}
										break
									}
									v605 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 0, 1))) = uint8(v605)
									v608 = int32(58)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v608)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 27, 1))) = uint8(v608)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(71)
									v614 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 71, 1))) = uint8(v614)
									v621 = v614
								}
								m.G0 = v10 + int32(768)
								return v621
							}
						}
					}
				}
			} else {
				v94 = F_wc_GetErrorNodeErr(m)
				mBase = m.M
				v95 = m.ExcPending
				if v95 != 0 {
					return int32(0)
				} else {
					v97 = v10 + int32(256)
					v100 = m.G0
					v102 = v100 - int32(80)
					m.G0 = v102
					if v97 != 0 {
						v107 = v97
					} else {
						v107 = int32(18995712)
					}
					F_SetErrorString(m, v94, v107)
					mBase = m.M
					m.G0 = v102 + int32(80)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = v10 + int32(256)
					F_my_printf_error(m, v94, int32(8516901), int32(128), v10+int32(48))
					mBase = m.M
					v130 = m.ExcPending
					if v130 != 0 {
						return int32(0)
					} else {
						v621 = int32(1)
						m.G0 = v10 + int32(768)
						return v621
					}
				}
			}
		}
	}
}
func F__ZL13lock_rec_lockbjPK11buf_block_tmP12dict_index_tP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v100 int64
	_ = v100
	var v102 int64
	_ = v102
	var v104 int64
	_ = v104
	var v106 int64
	_ = v106
	var v114 int64
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v136 int64
	_ = v136
	var v138 int32
	_ = v138
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v195 int32
	_ = v195
	var v207 int32
	_ = v207
	var v214 int32
	_ = v214
	var v226 int32
	_ = v226
	var v231 int32
	_ = v231
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v286 int32
	_ = v286
	var v298 int32
	_ = v298
	var v304 int32
	_ = v304
	var v311 int32
	_ = v311
	var v316 int32
	_ = v316
	var v317 int64
	_ = v317
	var v325 int32
	_ = v325
	var v335 int32
	_ = v335
	var v336 int64
	_ = v336
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v370 int32
	_ = v370
	var v379 int64
	_ = v379
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	var v402 int32
	_ = v402
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v420 int32
	_ = v420
	var v426 int32
	_ = v426
	var v428 int64
	_ = v428
	var v430 int32
	_ = v430
	var v439 int32
	_ = v439
	var v442 int64
	_ = v442
	var v444 int32
	_ = v444
	var v447 int32
	_ = v447
	var v452 int32
	_ = v452
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v471 int32
	_ = v471
	var v473 int64
	_ = v473
	var v475 int32
	_ = v475
	var v484 int32
	_ = v484
	var v487 int64
	_ = v487
	var v489 int32
	_ = v489
	var v493 int32
	_ = v493
	var v499 int32
	_ = v499
	var v516 int32
	_ = v516
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v537 int32
	_ = v537
	var v550 int64
	_ = v550
	var v552 int32
	_ = v552
	var v555 int32
	_ = v555
	var v560 int32
	_ = v560
	var v565 int32
	_ = v565
	var v575 int32
	_ = v575
	var v588 int64
	_ = v588
	var v590 int32
	_ = v590
	var v593 int32
	_ = v593
	var v595 int32
	_ = v595
	var v599 int32
	_ = v599
	var v606 int32
	_ = v606
	var v613 int32
	_ = v613
	var v615 int32
	_ = v615
	var v627 int32
	_ = v627
	var v636 int32
	_ = v636
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v644 int32
	_ = v644
	var v650 int32
	_ = v650
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v658 int32
	_ = v658
	var v663 int32
	_ = v663
	var v667 int32
	_ = v667
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v693 int32
	_ = v693
	var v694 int32
	_ = v694
	var v696 int32
	_ = v696
	var v697 int64
	_ = v697
	var v700 int32
	_ = v700
	var v713 int32
	_ = v713
	var v717 int64
	_ = v717
	var v719 int32
	_ = v719
	var v722 int32
	_ = v722
	var v733 int32
	_ = v733
	var v734 int32
	_ = v734
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v748 int32
	_ = v748
	var v751 int32
	_ = v751
	var v753 int32
	_ = v753
	var v756 int32
	_ = v756
	var v759 int32
	_ = v759
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v764 int32
	_ = v764
	var v765 int32
	_ = v765
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v776 int32
	_ = v776
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v784 int32
	_ = v784
	var v786 int64
	_ = v786
	var v788 int64
	_ = v788
	var v791 int64
	_ = v791
	var v797 int32
	_ = v797
	var v801 int32
	_ = v801
	var v802 int32
	_ = v802
	var v805 int32
	_ = v805
	var v806 int32
	_ = v806
	var v810 int32
	_ = v810
	var v815 int32
	_ = v815
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v832 int32
	_ = v832
	var v841 int64
	_ = v841
	var v843 int32
	_ = v843
	var v846 int32
	_ = v846
	var v848 int32
	_ = v848
	var v850 int32
	_ = v850
	var v854 int32
	_ = v854
	var v864 int32
	_ = v864
	var v873 int32
	_ = v873
	var v875 int32
	_ = v875
	var v882 int32
	_ = v882
	var v888 int32
	_ = v888
	var v890 int64
	_ = v890
	var v892 int32
	_ = v892
	var v901 int32
	_ = v901
	var v904 int64
	_ = v904
	var v906 int32
	_ = v906
	var v909 int32
	_ = v909
	var v914 int32
	_ = v914
	var v923 int32
	_ = v923
	var v925 int32
	_ = v925
	var v933 int32
	_ = v933
	var v935 int64
	_ = v935
	var v937 int32
	_ = v937
	var v946 int32
	_ = v946
	var v949 int64
	_ = v949
	var v951 int32
	_ = v951
	var v955 int32
	_ = v955
	var v961 int32
	_ = v961
	var v978 int32
	_ = v978
	var v983 int32
	_ = v983
	var v997 int32
	_ = v997
	var v1001 int32
	_ = v1001
	var v1002 int64
	_ = v1002
	var v1008 int32
	_ = v1008
	var v1010 int32
	_ = v1010
	var v1014 int32
	_ = v1014
	var v1017 int32
	_ = v1017
	var v1018 int32
	_ = v1018
	var v1022 int32
	_ = v1022
	var v1024 int32
	_ = v1024
	var v1025 int32
	_ = v1025
	var v1028 int32
	_ = v1028
	var v1029 int32
	_ = v1029
	var v1043 int32
	_ = v1043
	var v1050 int32
	_ = v1050
	var v1054 int32
	_ = v1054
	var v1062 int32
	_ = v1062
	var v1064 int32
	_ = v1064
	var v1073 int32
	_ = v1073
	var v1077 int32
	_ = v1077
	var v1078 int32
	_ = v1078
	var v1079 int32
	_ = v1079
	var v1081 int32
	_ = v1081
	var v1085 int32
	_ = v1085
	var v1086 int32
	_ = v1086
	var v1088 int32
	_ = v1088
	var v1091 int32
	_ = v1091
	var v1095 int32
	_ = v1095
	var v1106 int32
	_ = v1106
	var v1110 int32
	_ = v1110
	var v1120 int32
	_ = v1120
	var v1121 int32
	_ = v1121
	var v1122 int32
	_ = v1122
	var v1126 int32
	_ = v1126
	var v1129 int32
	_ = v1129
	var v1133 int32
	_ = v1133
	var v1135 int32
	_ = v1135
	var v1137 int32
	_ = v1137
	var v1153 int32
	_ = v1153
	v18 = m.G0
	v20 = v18 - int32(16)
	m.G0 = v20
	v22 = int32(40)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5+v22)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v22)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(1300))), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(1304))), 0, 4)))
	if v30 != v33 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v20 + int32(16)
	return v1153
L2:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4)))
	v46 = v30
	goto L5
L3:
	;
	v88 = int32(0)
	goto L4
L4:
	;
	v93 = int32(0)
	v94 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567280), int32(0), 4)))))
	if v94&int32(256) == v93 {
		goto L12
	} else {
		goto L13
	}
L5:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	if v57 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v88 = v39
	goto L4
L7:
	;
	v73 = v46 + int32(4)
	if v73 != v33 {
		v46 = v73
		goto L5
	} else {
		goto L11
	}
L8:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 40, 4)))
	if v39 != v60 {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 56, 4)))
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1&int32(7)+int32(16872560)+v62&int32(7)*int32(5))), 0, 1))))
	if v68 == int32(0) {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	v1153 = int32(0)
	goto L1
L11:
	;
	goto L6
L12:
	;
	goto L19
L13:
	;
	v100 = int64(1)
	v102 = base.AtomicRmwAdd64(m, int32(792), int32(27548464), v100)
	v104 = v102 + v100
	v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27549264, 0, 8)))
	if base.Ui64(v104) <= base.Ui64(v106) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27549264, 0, 8))) = v104
	goto L12
L15:
	;
	goto L288
L16:
	;
	goto L285
L17:
	;
	v1043 = int32(9)
	goto L16
L18:
	;
	v1010 = int32(0)
	if l0 != 0 {
		v1043 = v1010
		goto L16
	} else {
		goto L283
	}
L19:
	;
	goto L22
L21:
	;
	v1001 = int32(m.ExcTag)
	v1002 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v20
	F__ZN9LockGuardD2Ev(m, v997)
	mBase = m.M
	v1008 = m.ExcPending
	if v1008 != 0 {
		goto L281
	} else {
		goto L282
	}
L22:
	;
	v114 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v115 = F__ZN9LockGuardC2ERN10lock_sys_t10hash_tableE9page_id_t(m, v20+int32(12), int32(27585512), v114)
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	if v118 != 0 {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	v997 = v88
	goto L21
L25:
	;
	goto L23
L26:
	;
	goto L36
L27:
	;
	v125 = v118
	goto L30
L28:
	;
	goto L29
L29:
	;
	v156 = int32(9)
	if l0 != 0 {
		v1062 = v156
		v1064 = v117
		goto L15
	} else {
		goto L34
	}
L30:
	;
	v136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 40, 8)))
	if v136 == v114 {
		goto L26
	} else {
		goto L32
	}
L31:
	;
	goto L29
L32:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16, 4)))
	if v138 != 0 {
		v125 = v138
		goto L30
	} else {
		goto L33
	}
L33:
	;
	goto L31
L34:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	v160 = F__Z15lock_rec_createRK21conflicting_lock_infoj9page_id_tPKhmP12dict_index_tP5trx_tb(m, int32(16872520), l1, v114, v158, l3, l4, v27, int32(0))
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		v997 = v115
		goto L21
	} else {
		goto L35
	}
L35:
	;
	v1062 = v156
	v1064 = v117
	goto L15
L36:
	;
	v163 = v27 + int32(88)
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 1))))
	if v170&int32(15) == int32(0) {
		goto L40
	} else {
		goto L41
	}
L37:
	;
	if v311 != 0 {
		goto L86
	} else {
		goto L87
	}
L39:
	;
	goto L37
L40:
	;
	v176 = int32(10)
	v178 = base.AtomicRmwCmpxchg32(m, v163, int32(4), int32(0), v176)
	v311 = v178 & v176
	goto L39
L41:
	;
	goto L42
L42:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 4, 4)))
	v184 = v182 & int32(1073741823)
	v185 = m.G1
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+int32(4))), 0, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 20, 4)))
	if v184 != v189 {
		goto L47
	} else {
		goto L48
	}
L43:
	;
	v311 = v304
	goto L39
L44:
	;
	v304 = v298
	goto L43
L45:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 16, 4))) = v274
	v277 = v188 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 12, 4))) = v277
	v280 = v27 + int32(104)
	if v274 != v277 {
		goto L82
	} else {
		goto L83
	}
L46:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 8, 4)))
	if v261 == int32(0) {
		v271 = v258
		goto L45
	} else {
		goto L78
	}
L47:
	;
	v214 = int32(56)
	if v184 == int32(1073741822) {
		v298 = v214
		goto L44
	} else {
		goto L54
	}
L48:
	;
	if v181&int32(8) == int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	if v181&int32(3) != int32(1) {
		goto L47
	} else {
		goto L52
	}
L50:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 20, 4)))
	if int32(0) <= v195 {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 20, 4))) = int32(0)
	v258 = v182 & int32(1073741824)
	goto L46
L52:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v207) {
		v298 = int32(6)
		goto L44
	} else {
		goto L53
	}
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 20, 4))) = v207 + int32(1)
	v304 = int32(0)
	goto L43
L54:
	;
	if v184 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	if v181&int32(128) != 0 {
		goto L61
	} else {
		goto L62
	}
L56:
	;
	if v182 == int32(0) {
		goto L55
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	v304 = int32(10)
	goto L43
L59:
	;
	if v181&int32(4) != 0 {
		goto L55
	} else {
		goto L60
	}
L60:
	;
	goto L58
L61:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 76, 4)))
	if v226 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L62:
	;
	v239 = v189
	goto L63
L63:
	;
	v244 = base.AtomicRmwCmpxchg32(m, v163, int32(4), v182, v239|v182&int32(1073741824))
	if v182 != v244 {
		goto L70
	} else {
		goto L71
	}
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 76, 4))) = int32(-12)
	goto L66
L65:
	;
	goto L66
L66:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 80, 4))) = v27 + int32(104)
	if v231 != 0 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v237 = v189 | int32(-2147483648)
	goto L69
L68:
	;
	v237 = v189
	goto L69
L69:
	;
	v239 = v237
	goto L63
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 80, 4))) = int32(0)
	v248 = int32(12)
	if v181&v248 == v248 {
		goto L73
	} else {
		goto L74
	}
L71:
	;
	goto L72
L72:
	;
	if v181&int32(8) == int32(0) {
		v271 = v182
		goto L45
	} else {
		goto L77
	}
L73:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 8, 4)))
	if v252 != 0 {
		v298 = v214
		goto L44
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	v304 = int32(10)
	goto L43
L76:
	;
	goto L75
L77:
	;
	v258 = v182
	goto L46
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 80, 4))) = int32(0)
	if v181&int32(4) != 0 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v270 = int32(56)
	goto L81
L80:
	;
	v270 = int32(10)
	goto L81
L81:
	;
	v304 = v270
	goto L43
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274-int32(4))), 0, 4))) = v280
	goto L84
L83:
	;
	goto L84
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 72, 4))) = v280
	v286 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 80, 4))) = v286
	if v271 == v286 {
		v298 = v286
		goto L44
	} else {
		goto L85
	}
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 20, 4))) = int32(0)
	v298 = int32(62)
	goto L44
L86:
	;
	F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v163)
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		v997 = v115
		goto L21
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	v317 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 40, 8)))
	v325 = v125
	goto L91
L89:
	;
	goto L88
L90:
	;
	if l3 == int32(1) {
		goto L100
	} else {
		goto L101
	}
L91:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 16, 4)))
	if v335 != 0 {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
	if v338 != v27 {
		goto L90
	} else {
		goto L97
	}
L93:
	;
	v336 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 40, 8)))
	if v336 != v317 {
		v325 = v335
		goto L91
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	goto L92
L96:
	;
	goto L90
L97:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 56, 4)))
	if v340 != l1 {
		goto L90
	} else {
		goto L98
	}
L98:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+int32(48))), 0, 4)))
	if base.Ui32(l3) < base.Ui32(v344) {
		goto L18
	} else {
		goto L99
	}
L99:
	;
	goto L90
L100:
	;
	v351 = l1
	goto L102
L101:
	;
	v351 = l1 | int32(1024)
	goto L102
L102:
	;
	if l1&int32(-264) != 0 {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v354 = l1
	goto L105
L104:
	;
	v354 = v351
	goto L105
L105:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	v356 = int32(0)
	if v355 == v356 {
		v516 = v356
		goto L107
	} else {
		goto L108
	}
L106:
	;
	if v516 == int32(0) {
		goto L149
	} else {
		goto L150
	}
L107:
	;
	goto L106
L108:
	;
	v370 = v355
	goto L109
L109:
	;
	v379 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 40, 8)))
	if v379 != v114 {
		goto L112
	} else {
		goto L113
	}
L110:
	;
	v388 = int32(base.Ui32(l3) >> (uint(int32(3)) % 32))
	v392 = v354&int32(7) + int32(16872560)
	if l3 != int32(1) {
		goto L118
	} else {
		goto L119
	}
L111:
	;
	goto L110
L112:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 16, 4)))
	if v386 != 0 {
		v370 = v386
		goto L109
	} else {
		goto L116
	}
L113:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 48, 4)))
	if base.Ui32(v381) <= base.Ui32(l3) {
		goto L112
	} else {
		goto L114
	}
L114:
	;
	v384 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370+int32(base.Ui32(l3)>>(uint(int32(3))%32)))), 64, 1))))
	if int32(1)<<(uint(l3&int32(7))%32)&v384 != 0 {
		goto L111
	} else {
		goto L115
	}
L115:
	;
	goto L112
L116:
	;
	v516 = v356
	goto L107
L117:
	;
	v516 = v499
	goto L107
L118:
	;
	v402 = v370
	goto L121
L119:
	;
	goto L120
L120:
	;
	v452 = v370
	goto L137
L121:
	;
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 4)))
	if v411 != v27 {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v428 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 40, 8)))
	v430 = v402
	goto L131
L124:
	;
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 56, 4)))
	if v413&int32(2304) != 0 {
		goto L123
	} else {
		goto L125
	}
L125:
	;
	if v354&int32(1536)&v413 != 0 {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v420 = int32(0)
	goto L128
L127:
	;
	v420 = v413 & int32(1536)
	goto L128
L128:
	;
	if v420 != 0 {
		goto L123
	} else {
		goto L129
	}
L129:
	;
	v426 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392+v413&int32(7)*int32(5))), 0, 1))))
	if v426 != 0 {
		v499 = v402
		goto L117
	} else {
		goto L130
	}
L130:
	;
	goto L123
L131:
	;
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 16, 4)))
	if v439 == int32(0) {
		v516 = v356
		goto L107
	} else {
		goto L133
	}
L132:
	;
	v402 = v439
	goto L121
L133:
	;
	v442 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 40, 8)))
	if v442 != v428 {
		v430 = v439
		goto L131
	} else {
		goto L134
	}
L134:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 48, 4)))
	if base.Ui32(v444) <= base.Ui32(l3) {
		v430 = v439
		goto L131
	} else {
		goto L135
	}
L135:
	;
	v447 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439+v388)), 64, 1))))
	if int32(1)<<(uint(l3&int32(7))%32)&v447 == int32(0) {
		v430 = v439
		goto L131
	} else {
		goto L136
	}
L136:
	;
	goto L132
L137:
	;
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 0, 4)))
	if v461 != v27 {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v473 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 40, 8)))
	v475 = v452
	goto L143
L140:
	;
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 56, 4)))
	if v463&int32(2304) != 0 {
		goto L139
	} else {
		goto L141
	}
L141:
	;
	v471 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392+v463&int32(7)*int32(5))), 0, 1))))
	if v471 != 0 {
		v499 = v452
		goto L117
	} else {
		goto L142
	}
L142:
	;
	goto L139
L143:
	;
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 16, 4)))
	if v484 == int32(0) {
		v516 = v356
		goto L107
	} else {
		goto L145
	}
L144:
	;
	v452 = v484
	goto L137
L145:
	;
	v487 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 40, 8)))
	if v487 != v473 {
		v475 = v484
		goto L143
	} else {
		goto L146
	}
L146:
	;
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 48, 4)))
	if base.Ui32(v489) < base.Ui32(int32(2)) {
		v475 = v484
		goto L143
	} else {
		goto L147
	}
L147:
	;
	v493 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484+v388)), 64, 1))))
	if v493&int32(2) == int32(0) {
		v475 = v484
		goto L143
	} else {
		goto L148
	}
L148:
	;
	goto L144
L149:
	;
	v521 = v20 + int32(4)
	v522 = int32(0)
	if l3 == int32(1) {
		goto L155
	} else {
		goto L156
	}
L150:
	;
	goto L151
L151:
	;
	v806 = int32(0)
	if l1 == v354 {
		v1043 = v806
		goto L16
	} else {
		goto L234
	}
L152:
	;
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	if v744 != 0 {
		goto L217
	} else {
		goto L218
	}
L153:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 4, 4))) = v733
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 0, 4))) = v734
	goto L152
L154:
	;
	v613 = l1 & int32(512)
	v615 = l1 & int32(2048)
	if v615 != 0 {
		goto L178
	} else {
		goto L179
	}
L155:
	;
	if v355 == int32(0) {
		goto L158
	} else {
		goto L159
	}
L156:
	;
	goto L157
L157:
	;
	if v355 == int32(0) {
		goto L168
	} else {
		goto L169
	}
L158:
	;
	v733 = v522
	v734 = v522
	goto L153
L159:
	;
	goto L160
L160:
	;
	v537 = v355
	goto L161
L161:
	;
	v550 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 40, 8)))
	if v550 != v114 {
		goto L163
	} else {
		goto L164
	}
L162:
	;
	v733 = v522
	v734 = v522
	goto L153
L163:
	;
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 16, 4)))
	if v560 != 0 {
		v537 = v560
		goto L161
	} else {
		goto L167
	}
L164:
	;
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 48, 4)))
	if base.Ui32(v552) < base.Ui32(int32(2)) {
		goto L163
	} else {
		goto L165
	}
L165:
	;
	v555 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 64, 1))))
	if v555&int32(2) == int32(0) {
		goto L163
	} else {
		goto L166
	}
L166:
	;
	v599 = v537
	v606 = v522
	goto L154
L167:
	;
	goto L162
L168:
	;
	v733 = v522
	v734 = v522
	goto L153
L169:
	;
	goto L170
L170:
	;
	v565 = int32(3)
	v575 = v355
	goto L171
L171:
	;
	v588 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 40, 8)))
	if v588 != v114 {
		goto L173
	} else {
		goto L174
	}
L172:
	;
	v733 = int32(0)
	v734 = v522
	goto L153
L173:
	;
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 16, 4)))
	if v595 != 0 {
		v575 = v595
		goto L171
	} else {
		goto L177
	}
L174:
	;
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 48, 4)))
	if base.Ui32(v590) <= base.Ui32(l3) {
		goto L173
	} else {
		goto L175
	}
L175:
	;
	v593 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575+int32(base.Ui32(l3)>>(uint(v565)%32)))), 64, 1))))
	if int32(1)<<(uint(l3&int32(7))%32)&v593 != 0 {
		v599 = v575
		v606 = base.B2i32(l1&int32(519) == v565)
		goto L154
	} else {
		goto L176
	}
L176:
	;
	goto L173
L177:
	;
	goto L172
L178:
	;
	v627 = int32(7)
	v636 = int32(0)
	v639 = v636
	v640 = v599
	v644 = v636
	v650 = v522
	goto L181
L179:
	;
	if int32(base.Ui32(v613)>>(uint(int32(9))%32))|base.B2i32(l3 == int32(1)) == int32(0) {
		goto L178
	} else {
		goto L180
	}
L180:
	;
	v733 = int32(0)
	v734 = v522
	goto L153
L181:
	;
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640)), 0, 4)))
	v654 = base.B2i32(v653 == v27)
	if v606&v654 == int32(0) {
		goto L186
	} else {
		goto L187
	}
L182:
	;
	v733 = int32(0)
	v734 = v640
	goto L153
L183:
	;
	goto L182
L184:
	;
	v697 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640)), 40, 8)))
	v700 = v640
	goto L209
L185:
	;
	v693 = v689
	v694 = v690
	v696 = int32(1)
	goto L184
L186:
	;
	if v653 == v27 {
		goto L189
	} else {
		goto L190
	}
L187:
	;
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640)), 56, 4)))
	if v658&int32(774) != int32(2) {
		goto L186
	} else {
		goto L188
	}
L188:
	;
	v689 = v640
	v690 = v644
	goto L185
L189:
	;
	v693 = v640
	v694 = v644
	v696 = v650
	goto L184
L190:
	;
	goto L191
L191:
	;
	v663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640)), 56, 4)))
	v667 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1&v627*int32(5)+int32(16872528)+v663&int32(7))), 0, 1))))
	if v667 != 0 {
		goto L192
	} else {
		goto L193
	}
L192:
	;
	v693 = v640
	v694 = v644
	v696 = v650
	goto L184
L193:
	;
	goto L194
L194:
	;
	if v615 != 0 {
		goto L195
	} else {
		goto L196
	}
L195:
	;
	if v663&int32(2048) != 0 {
		goto L198
	} else {
		goto L199
	}
L196:
	;
	if v663&int32(512) == int32(0) {
		goto L195
	} else {
		goto L197
	}
L197:
	;
	v693 = v640
	v694 = v644
	v696 = v650
	goto L184
L198:
	;
	v693 = v640
	v694 = v644
	v696 = v650
	goto L184
L199:
	;
	goto L200
L200:
	;
	if int32(base.Ui32(v663&int32(1024))>>(uint(int32(10))%32))&base.B2i32(v613 != int32(0)) != 0 {
		goto L201
	} else {
		goto L202
	}
L201:
	;
	v693 = v640
	v694 = v644
	v696 = v650
	goto L184
L202:
	;
	goto L203
L203:
	;
	if v606&v650 == int32(0) {
		goto L183
	} else {
		goto L204
	}
L204:
	;
	if v663&int32(25344) != int32(256) {
		goto L183
	} else {
		goto L205
	}
L205:
	;
	if v644 != 0 {
		goto L206
	} else {
		goto L207
	}
L206:
	;
	v688 = v644
	goto L208
L207:
	;
	v688 = v639
	goto L208
L208:
	;
	v689 = v639
	v690 = v688
	goto L185
L209:
	;
	v713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 16, 4)))
	if v713 == int32(0) {
		goto L211
	} else {
		goto L212
	}
L210:
	;
	v639 = v693
	v640 = v713
	v644 = v694
	v650 = v696
	goto L181
L211:
	;
	v733 = v694
	v734 = int32(0)
	goto L153
L212:
	;
	goto L213
L213:
	;
	v717 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 40, 8)))
	if v717 != v697 {
		v700 = v713
		goto L209
	} else {
		goto L214
	}
L214:
	;
	v719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 48, 4)))
	if base.Ui32(v719) <= base.Ui32(l3) {
		v700 = v713
		goto L209
	} else {
		goto L215
	}
L215:
	;
	v722 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713+int32(base.Ui32(l3)>>(uint(int32(3))%32)))), 64, 1))))
	if int32(1)<<(uint(l3&v627)%32)&v722 == int32(0) {
		v700 = v713
		goto L209
	} else {
		goto L216
	}
L216:
	;
	goto L210
L217:
	;
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	v746 = int32(40)
	v748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5+v746)), 0, 4)))
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v748+v746)), 0, 4)))
	v753 = base.AtomicLoad32_8u(m, v751, int32(192))
	if v753 == int32(1) {
		goto L220
	} else {
		goto L221
	}
L218:
	;
	goto L219
L219:
	;
	if l0 == int32(0) {
		goto L230
	} else {
		goto L231
	}
L220:
	;
	v756 = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 1496, 4))) = v756
	v1043 = v756
	goto L16
L221:
	;
	goto L222
L222:
	;
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 1464, 4)))
	if v759 == int32(0) {
		goto L223
	} else {
		goto L224
	}
L223:
	;
	v773 = F__Z15lock_rec_createRK21conflicting_lock_infoj9page_id_tPKhmP12dict_index_tP5trx_tb(m, v20+int32(4), l1|int32(256), v114, v745, l3, l4, v751, int32(1))
	mBase = m.M
	v774 = m.ExcPending
	if v774 != 0 {
		v997 = v115
		goto L21
	} else {
		goto L227
	}
L224:
	;
	v762 = F__Z21thd_lock_wait_timeoutP3THD(m, v759)
	mBase = m.M
	v763 = m.ExcPending
	if v763 != 0 {
		v997 = v115
		goto L21
	} else {
		goto L225
	}
L225:
	;
	v764 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 0, 4)))
	if v764 != 0 {
		goto L223
	} else {
		goto L226
	}
L226:
	;
	v765 = int32(33)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 1496, 4))) = v765
	v1043 = v765
	goto L16
L227:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 196, 4))) = l5
	v776 = int32(15)
	v778 = int32(0)
	v779 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567280), int32(0), 4)))))
	if v779&int32(64) == v778 {
		v1043 = v776
		goto L16
	} else {
		goto L228
	}
L228:
	;
	v784 = int32(27549064)
	v786 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27549064, 0, 8)))
	v788 = v786 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27549064, 0, 8))) = v788
	v791 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27549072, 0, 8)))
	if v786 < v791 {
		v1043 = v776
		goto L16
	} else {
		goto L229
	}
L229:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27549072, 0, 8))) = v788
	v1043 = v776
	goto L16
L230:
	;
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	F__ZL21lock_rec_add_to_queueRK21conflicting_lock_infojRK11hash_cell_t9page_id_tPKhmP12dict_index_tP5trx_tbb(m, v20+int32(4), l1, v801, v114, v802, l3, l4, v27, int32(1))
	mBase = m.M
	v805 = m.ExcPending
	if v805 != 0 {
		v997 = v115
		goto L21
	} else {
		goto L233
	}
L231:
	;
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	if v797 != 0 {
		goto L230
	} else {
		goto L232
	}
L232:
	;
	v1043 = int32(0)
	goto L16
L233:
	;
	goto L17
L234:
	;
	v810 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516+int32(57))), 0, 1))))
	if v810&int32(4) == int32(0) {
		v1043 = v806
		goto L16
	} else {
		goto L235
	}
L235:
	;
	v815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	v817 = l1 | int32(512)
	v818 = int32(0)
	if v355 == v818 {
		v978 = v818
		goto L237
	} else {
		goto L238
	}
L236:
	;
	if v978 != 0 {
		v1043 = v806
		goto L16
	} else {
		goto L279
	}
L237:
	;
	goto L236
L238:
	;
	v832 = v355
	goto L239
L239:
	;
	v841 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 40, 8)))
	if v841 != v114 {
		goto L242
	} else {
		goto L243
	}
L240:
	;
	v850 = int32(base.Ui32(l3) >> (uint(int32(3)) % 32))
	v854 = v817&int32(7) + int32(16872560)
	if l3 != int32(1) {
		goto L248
	} else {
		goto L249
	}
L241:
	;
	goto L240
L242:
	;
	v848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 16, 4)))
	if v848 != 0 {
		v832 = v848
		goto L239
	} else {
		goto L246
	}
L243:
	;
	v843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 48, 4)))
	if base.Ui32(v843) <= base.Ui32(l3) {
		goto L242
	} else {
		goto L244
	}
L244:
	;
	v846 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832+int32(base.Ui32(l3)>>(uint(int32(3))%32)))), 64, 1))))
	if int32(1)<<(uint(l3&int32(7))%32)&v846 != 0 {
		goto L241
	} else {
		goto L245
	}
L245:
	;
	goto L242
L246:
	;
	v978 = v818
	goto L237
L247:
	;
	v978 = v961
	goto L237
L248:
	;
	v864 = v832
	goto L251
L249:
	;
	goto L250
L250:
	;
	v914 = v832
	goto L267
L251:
	;
	v873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v864)), 0, 4)))
	if v873 != v27 {
		goto L253
	} else {
		goto L254
	}
L253:
	;
	v890 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v864)), 40, 8)))
	v892 = v864
	goto L261
L254:
	;
	v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v864)), 56, 4)))
	if v875&int32(2304) != 0 {
		goto L253
	} else {
		goto L255
	}
L255:
	;
	if v817&int32(1536)&v875 != 0 {
		goto L256
	} else {
		goto L257
	}
L256:
	;
	v882 = int32(0)
	goto L258
L257:
	;
	v882 = v875 & int32(1536)
	goto L258
L258:
	;
	if v882 != 0 {
		goto L253
	} else {
		goto L259
	}
L259:
	;
	v888 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854+v875&int32(7)*int32(5))), 0, 1))))
	if v888 != 0 {
		v961 = v864
		goto L247
	} else {
		goto L260
	}
L260:
	;
	goto L253
L261:
	;
	v901 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v892)), 16, 4)))
	if v901 == int32(0) {
		v978 = v818
		goto L237
	} else {
		goto L263
	}
L262:
	;
	v864 = v901
	goto L251
L263:
	;
	v904 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v901)), 40, 8)))
	if v904 != v890 {
		v892 = v901
		goto L261
	} else {
		goto L264
	}
L264:
	;
	v906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v901)), 48, 4)))
	if base.Ui32(v906) <= base.Ui32(l3) {
		v892 = v901
		goto L261
	} else {
		goto L265
	}
L265:
	;
	v909 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v901+v850)), 64, 1))))
	if int32(1)<<(uint(l3&int32(7))%32)&v909 == int32(0) {
		v892 = v901
		goto L261
	} else {
		goto L266
	}
L266:
	;
	goto L262
L267:
	;
	v923 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v914)), 0, 4)))
	if v923 != v27 {
		goto L269
	} else {
		goto L270
	}
L269:
	;
	v935 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v914)), 40, 8)))
	v937 = v914
	goto L273
L270:
	;
	v925 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v914)), 56, 4)))
	if v925&int32(2304) != 0 {
		goto L269
	} else {
		goto L271
	}
L271:
	;
	v933 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854+v925&int32(7)*int32(5))), 0, 1))))
	if v933 != 0 {
		v961 = v914
		goto L247
	} else {
		goto L272
	}
L272:
	;
	goto L269
L273:
	;
	v946 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 16, 4)))
	if v946 == int32(0) {
		v978 = v818
		goto L237
	} else {
		goto L275
	}
L274:
	;
	v914 = v946
	goto L267
L275:
	;
	v949 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v946)), 40, 8)))
	if v949 != v935 {
		v937 = v946
		goto L273
	} else {
		goto L276
	}
L276:
	;
	v951 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v946)), 48, 4)))
	if base.Ui32(v951) < base.Ui32(int32(2)) {
		v937 = v946
		goto L273
	} else {
		goto L277
	}
L277:
	;
	v955 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v946+v850)), 64, 1))))
	if v955&int32(2) == int32(0) {
		v937 = v946
		goto L273
	} else {
		goto L278
	}
L278:
	;
	goto L274
L279:
	;
	F__ZL21lock_rec_add_to_queueRK21conflicting_lock_infojRK11hash_cell_t9page_id_tPKhmP12dict_index_tP5trx_tbb(m, int32(16872520), v817, v355, v114, v815, l3, l4, v27, int32(1))
	mBase = m.M
	v983 = m.ExcPending
	if v983 != 0 {
		v997 = v115
		goto L21
	} else {
		goto L280
	}
L280:
	;
	v1043 = v806
	goto L16
L281:
	;
	return int32(0)
L282:
	;
	{
		m.ExcTag = uint32(v1001)
		m.ExcVals[0] = uint64(v1002)
		m.ExcPending = 1
	}
	goto L281
L283:
	;
	v1014 = int32(1) << (uint(l3&int32(7)) % 32)
	v1017 = v125 + int32(base.Ui32(l3)>>(uint(int32(3))%32))
	v1018 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017)), 64, 1))))
	if v1014&v1018 != 0 {
		v1043 = v1010
		goto L16
	} else {
		goto L284
	}
L284:
	;
	v1022 = v1014 | v1018
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017-int32(-64))), 0, 1))) = uint8(v1022)
	v1024 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 1328, 4)))
	v1025 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 1328, 4))) = v1024 + v1025
	v1028 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
	v1029 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 1332, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 1332, 4))) = v1029 + v1025
	goto L17
L285:
	;
	v1050 = F___pthread_mutex_unlock(m, v163)
	mBase = m.M
	goto L286
L286:
	;
	v1054 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	v1062 = v1043
	v1064 = v1054
	goto L15
L288:
	;
	v1073 = F___pthread_mutex_lock(m, int32(27585440))
	mBase = m.M
	v1077 = int32(0)
	v1078 = base.AtomicRmwSub32(m, v1064&int32(-64), v1077, int32(-2147483648))
	v1079 = int32(27585464)
	v1081 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585464, 0, 4)))
	if v1081 == v1077 {
		goto L292
	} else {
		goto L293
	}
L289:
	;
	goto L301
L291:
	;
	v1106 = F___pthread_mutex_unlock(m, int32(27585440))
	mBase = m.M
	goto L289
L292:
	;
	v1085 = F___private_cond_signal(m, v1079, int32(1))
	mBase = m.M
	goto L291
L293:
	;
	goto L294
L294:
	;
	v1086 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585464, 12, 4)))
	if v1086 != 0 {
		goto L295
	} else {
		goto L296
	}
L295:
	;
	v1088 = int32(27585472)
	goto L298
L296:
	;
	goto L297
L297:
	;
	goto L291
L298:
	;
	v1091 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585472, 0, 4)))
	v1095 = base.AtomicRmwCmpxchg32(m, v1088, int32(0), v1091, v1091+int32(1))
	if v1091 != v1095 {
		goto L298
	} else {
		goto L300
	}
L299:
	;
	F___wasilibc_futex_wake_wasix(m, v1088, int32(1))
	mBase = m.M
	goto L297
L300:
	;
	goto L299
L301:
	;
	v1110 = int32(27585408)
	goto L305
L302:
	;
	v1153 = v1062
	goto L1
L304:
	;
	goto L302
L305:
	;
	v1120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585408, 4, 4)))
	v1121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585408, 0, 4)))
	v1122 = int32(1)
	v1126 = v1121 & int32(2147483647)
	if v1126 != v1122 {
		goto L307
	} else {
		goto L308
	}
L306:
	;
	if v1133 != 0 {
		goto L314
	} else {
		goto L315
	}
L307:
	;
	v1129 = v1121 - v1122
	goto L309
L308:
	;
	v1129 = int32(0)
	goto L309
L309:
	;
	if v1126 != int32(2147483647) {
		goto L310
	} else {
		goto L311
	}
L310:
	;
	v1133 = v1129
	goto L312
L311:
	;
	v1133 = int32(0)
	goto L312
L312:
	;
	v1135 = base.AtomicRmwCmpxchg32(m, v1110, int32(0), v1121, v1133)
	if v1135 != v1121 {
		goto L305
	} else {
		goto L313
	}
L313:
	;
	goto L306
L314:
	;
	goto L304
L315:
	;
	v1137 = int32(0)
	if base.B2i32(v1120 == v1137)&base.B2i32(v1137 <= v1121) != 0 {
		goto L314
	} else {
		goto L316
	}
L316:
	;
	F___wasilibc_futex_wake_wasix(m, v1110, v1126)
	mBase = m.M
	goto L314
}
func F__ZL13restore_entryPvS_(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F_my_hash_insert(m, l1, l0)
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		return v3
	}
}
