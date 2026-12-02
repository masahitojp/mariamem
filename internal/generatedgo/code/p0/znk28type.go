package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK28Type_handler_datetime_common25Item_param_set_param_funcEP10Item_paramPPhm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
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
	var v23 int32
	_ = v23
	var v25, v25__h uint64
	_, _ = v25, v25__h
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37, v37__h uint64
	_, _ = v37, v37__h
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v113, v113__h uint64
	_, _ = v113, v113__h
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	v5 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(48)
	m.G0 = v12
	v14 = m.G1
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(372))), 0, 4)))
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 572, 1))))
	if v18 == int32(0) {
		if base.Ui32(int32(36)) <= base.Ui32(l3) {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			base.Simd_p_fx205(m, v23, v12)
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = v32
		} else {
			v35 = v12 + int32(8)
			v37, v37__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v35, int32(16), v37, v37__h)
			base.Simd_p_v128_store(m, v35, int32(0), v37, v37__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 32, 4))) = int32(1)
		}
		v45 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 1))) = uint8(v45)
		F__ZN10Item_param8set_timeEP13st_mysql_time25enum_mysql_timestamp_typej(m, l1, v12+int32(8), int32(1), int32(19))
		mBase = m.M
		v52 = m.ExcPending
		if v52 != 0 {
			return
		} else {
			m.G0 = v12 + int32(48)
			return
		}
	} else {
		v53 = m.G1
		v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+int32(372))), 0, 4)))
		v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 572, 1))))
		if v57 != int32(1) {
			v101 = l3
			if base.Ui32(int32(4)) <= base.Ui32(v101) {
				v120 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 1))) = uint8(v120)
				v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v123 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 2))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v123
				v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 2, 1))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v125
				v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 3, 1))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v127
				if base.Ui32(v101) <= base.Ui32(int32(6)) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = int32(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 8))) = int64(0)
					v144 = v5
				} else {
					v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 1))))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v135
					v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 5, 1))))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v137
					v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 6, 1))))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = v139
					if base.Ui32(v101) < base.Ui32(int32(11)) {
						v144 = v5
					} else {
						v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 7, 4)))
						v144 = v143
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = v144
				v147 = v101
			} else {
				v107 = v101
				v111 = v12 + int32(8)
				v113, v113__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v111, int32(16), v113, v113__h)
				base.Simd_p_v128_store(m, v111, int32(0), v113, v113__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 32, 4))) = int32(1)
				v147 = v107
			}
		} else {
			if l3 == int32(0) {
				v107 = v5
				v111 = v12 + int32(8)
				v113, v113__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v111, int32(16), v113, v113__h)
				base.Simd_p_v128_store(m, v111, int32(0), v113, v113__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 32, 4))) = int32(1)
				v147 = v107
			} else {
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))))
				if base.Ui32(v63) <= base.Ui32(int32(250)) {
					v67 = v62 + int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v67
					v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))))
					v96 = v67
					v97 = v69
					if base.Ui32(l3+v62) < base.Ui32(v97+v96) {
						v107 = v5
						v111 = v12 + int32(8)
						v113, v113__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v111, int32(16), v113, v113__h)
						base.Simd_p_v128_store(m, v111, int32(0), v113, v113__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 32, 4))) = int32(1)
						v147 = v107
					} else {
						v101 = v97
						if base.Ui32(int32(4)) <= base.Ui32(v101) {
							v120 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 1))) = uint8(v120)
							v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							v123 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 2))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v123
							v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 2, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v125
							v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 3, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v127
							if base.Ui32(v101) <= base.Ui32(int32(6)) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = int32(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 8))) = int64(0)
								v144 = v5
							} else {
								v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 1))))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v135
								v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 5, 1))))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v137
								v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 6, 1))))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = v139
								if base.Ui32(v101) < base.Ui32(int32(11)) {
									v144 = v5
								} else {
									v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 7, 4)))
									v144 = v143
								}
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = v144
							v147 = v101
						} else {
							v107 = v101
							v111 = v12 + int32(8)
							v113, v113__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v111, int32(16), v113, v113__h)
							base.Simd_p_v128_store(m, v111, int32(0), v113, v113__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 32, 4))) = int32(1)
							v147 = v107
						}
					}
				} else {
					switch v63 - int32(252) {
					case 0:
						if base.Ui32(l3) < base.Ui32(int32(3)) {
							v107 = v5
							v111 = v12 + int32(8)
							v113, v113__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v111, int32(16), v113, v113__h)
							base.Simd_p_v128_store(m, v111, int32(0), v113, v113__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 32, 4))) = int32(1)
							v147 = v107
						} else {
							v75 = v62 + int32(3)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v75
							v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 1, 2))))
							v96 = v75
							v97 = v77
							if base.Ui32(l3+v62) < base.Ui32(v97+v96) {
								v107 = v5
								v111 = v12 + int32(8)
								v113, v113__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v111, int32(16), v113, v113__h)
								base.Simd_p_v128_store(m, v111, int32(0), v113, v113__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 32, 4))) = int32(1)
								v147 = v107
							} else {
								v101 = v97
								if base.Ui32(int32(4)) <= base.Ui32(v101) {
									v120 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 1))) = uint8(v120)
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
									v123 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 2))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v123
									v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 2, 1))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v125
									v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 3, 1))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v127
									if base.Ui32(v101) <= base.Ui32(int32(6)) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = int32(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 8))) = int64(0)
										v144 = v5
									} else {
										v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 1))))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v135
										v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 5, 1))))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v137
										v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 6, 1))))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = v139
										if base.Ui32(v101) < base.Ui32(int32(11)) {
											v144 = v5
										} else {
											v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 7, 4)))
											v144 = v143
										}
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = v144
									v147 = v101
								} else {
									v107 = v101
									v111 = v12 + int32(8)
									v113, v113__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v111, int32(16), v113, v113__h)
									base.Simd_p_v128_store(m, v111, int32(0), v113, v113__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 32, 4))) = int32(1)
									v147 = v107
								}
							}
						}
					case 1:
						if base.Ui32(l3) < base.Ui32(int32(4)) {
							v107 = v5
							v111 = v12 + int32(8)
							v113, v113__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v111, int32(16), v113, v113__h)
							base.Simd_p_v128_store(m, v111, int32(0), v113, v113__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 32, 4))) = int32(1)
							v147 = v107
						} else {
							v81 = v62 + int32(4)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v81
							v83 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 1, 2))))
							v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+int32(3))), 0, 1))))
							v96 = v81
							v97 = v83 | v86<<(uint(int32(16))%32)
							if base.Ui32(l3+v62) < base.Ui32(v97+v96) {
								v107 = v5
								v111 = v12 + int32(8)
								v113, v113__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v111, int32(16), v113, v113__h)
								base.Simd_p_v128_store(m, v111, int32(0), v113, v113__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 32, 4))) = int32(1)
								v147 = v107
							} else {
								v101 = v97
								if base.Ui32(int32(4)) <= base.Ui32(v101) {
									v120 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 1))) = uint8(v120)
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
									v123 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 2))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v123
									v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 2, 1))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v125
									v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 3, 1))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v127
									if base.Ui32(v101) <= base.Ui32(int32(6)) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = int32(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 8))) = int64(0)
										v144 = v5
									} else {
										v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 1))))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v135
										v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 5, 1))))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v137
										v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 6, 1))))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = v139
										if base.Ui32(v101) < base.Ui32(int32(11)) {
											v144 = v5
										} else {
											v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 7, 4)))
											v144 = v143
										}
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = v144
									v147 = v101
								} else {
									v107 = v101
									v111 = v12 + int32(8)
									v113, v113__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v111, int32(16), v113, v113__h)
									base.Simd_p_v128_store(m, v111, int32(0), v113, v113__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 32, 4))) = int32(1)
									v147 = v107
								}
							}
						}
					default:
						if base.Ui32(l3) < base.Ui32(int32(9)) {
							v107 = v5
							v111 = v12 + int32(8)
							v113, v113__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v111, int32(16), v113, v113__h)
							base.Simd_p_v128_store(m, v111, int32(0), v113, v113__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 32, 4))) = int32(1)
							v147 = v107
						} else {
							v93 = v62 + int32(9)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v93
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 1, 4)))
							v96 = v93
							v97 = v95
							if base.Ui32(l3+v62) < base.Ui32(v97+v96) {
								v107 = v5
								v111 = v12 + int32(8)
								v113, v113__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v111, int32(16), v113, v113__h)
								base.Simd_p_v128_store(m, v111, int32(0), v113, v113__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 32, 4))) = int32(1)
								v147 = v107
							} else {
								v101 = v97
								if base.Ui32(int32(4)) <= base.Ui32(v101) {
									v120 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 1))) = uint8(v120)
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
									v123 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 2))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v123
									v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 2, 1))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v125
									v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 3, 1))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v127
									if base.Ui32(v101) <= base.Ui32(int32(6)) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = int32(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 8))) = int64(0)
										v144 = v5
									} else {
										v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 1))))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v135
										v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 5, 1))))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v137
										v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 6, 1))))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = v139
										if base.Ui32(v101) < base.Ui32(int32(11)) {
											v144 = v5
										} else {
											v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 7, 4)))
											v144 = v143
										}
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = v144
									v147 = v101
								} else {
									v107 = v101
									v111 = v12 + int32(8)
									v113, v113__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v111, int32(16), v113, v113__h)
									base.Simd_p_v128_store(m, v111, int32(0), v113, v113__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 32, 4))) = int32(1)
									v147 = v107
								}
							}
						}
					}
				}
			}
		}
		F__ZN10Item_param8set_timeEP13st_mysql_time25enum_mysql_timestamp_typej(m, l1, v12+int32(8), int32(1), int32(19))
		mBase = m.M
		v156 = m.ExcPending
		if v156 != 0 {
			return
		} else {
			v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v157 + v147
			m.G0 = v12 + int32(48)
			return
		}
	}
}
func F__ZNK28Type_handler_temporal_result25Item_param_set_from_valueEP3THDP10Item_paramPK19Type_all_attributesPK8st_value(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v18 int32
	_ = v18
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 10, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 1))) = uint8(v8)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v11 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 2))))
	v13 = l4 + int32(8)
	v14 = int32(0)
	v15, v15__h = base.Simd_p_v128_load_rng(m, v13, v14, int32(0), int32(32))
	v17, v17__h = base.Simd_p_v128_load_nc(m, v13, int32(16))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 108, 4))) = int32(2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = int32(18519836)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v14)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))) = uint16(v11)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 160, 4))) = v18
	base.Simd_p_v128_store(m, l2, int32(144), v17, v17__h)
	base.Simd_p_v128_store(m, l2, int32(128), v15, v15__h)
	v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
	v36 = v34 & int32(65534)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))) = uint16(v36)
	return v14
}
