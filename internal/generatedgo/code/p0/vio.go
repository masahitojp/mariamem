package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_vio_new(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int64
	_ = v13
	var v17 int32
	_ = v17
	var v20 int64
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v35 int64
	_ = v35
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v119 int64
	_ = v119
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16017580, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = l0
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16017588, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v17
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27456912, 0, 4)))
	v27 = F_my_malloc(m, int32(240), int32(16))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		return int32(0)
	} else {
		if v27 != 0 {
			base.MemoryFill(m, v27, int32(0), int32(240))
			v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16017580, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 8))) = v35
			v37 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 132, 4))) = v37
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 128, 4))) = l1
			v41 = l2 & v37
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 1))) = uint8(v41)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 152, 8))) = int64(-1)
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16017588, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = v46
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v22
			if l2&int32(2) != 0 {
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27456920, 0, 4)))
				v55 = F_my_malloc(m, int32(16384), int32(16))
				mBase = m.M
				v56 = m.ExcPending
				if v56 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 140, 4))) = v55
					if v55 != 0 {
						v59 = l2
					} else {
						v59 = int32(0)
					}
					v60 = v59
					if l1 == int32(4) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 164, 4))) = int32(1901)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 160, 4))) = int32(1902)
						v89 = int32(1903)
						v90 = int32(1905)
						v91 = int32(1906)
						v92 = int32(1907)
						v93 = int32(1904)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 164, 4))) = int32(1901)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 160, 4))) = int32(1908)
						v80 = v60 & int32(2)
						if v80 != 0 {
							v81 = int32(1909)
						} else {
							v81 = int32(1910)
						}
						if v80 != 0 {
							v84 = int32(1911)
						} else {
							v84 = int32(1912)
						}
						v89 = v81
						v90 = int32(1914)
						v91 = int32(1915)
						v92 = v84
						v93 = int32(1913)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 192, 4))) = int32(1916)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 172, 4))) = v91
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 168, 4))) = v92
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 212, 4))) = v90
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 208, 4))) = int32(1917)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 204, 4))) = int32(1918)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 188, 4))) = int32(1919)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 196, 4))) = int32(1920)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 228, 4))) = int32(1921)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 184, 4))) = int32(1922)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 180, 4))) = v93
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 224, 4))) = v89
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 216, 4))) = int32(1923)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 220, 4))) = int32(1924)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 176, 4))) = int32(1925)
					v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 8))) = v119
					v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = v121
					v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 128, 4)))
					if v125 == int32(2) {
						v128 = int32(8454578)
					} else {
						v128 = int32(8747774)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 136, 4))) = v128
					m.G0 = v10 + int32(32)
					return v27
				}
			} else {
				v60 = l2
				if l1 == int32(4) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 164, 4))) = int32(1901)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 160, 4))) = int32(1902)
					v89 = int32(1903)
					v90 = int32(1905)
					v91 = int32(1906)
					v92 = int32(1907)
					v93 = int32(1904)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 164, 4))) = int32(1901)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 160, 4))) = int32(1908)
					v80 = v60 & int32(2)
					if v80 != 0 {
						v81 = int32(1909)
					} else {
						v81 = int32(1910)
					}
					if v80 != 0 {
						v84 = int32(1911)
					} else {
						v84 = int32(1912)
					}
					v89 = v81
					v90 = int32(1914)
					v91 = int32(1915)
					v92 = v84
					v93 = int32(1913)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 192, 4))) = int32(1916)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 172, 4))) = v91
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 168, 4))) = v92
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 212, 4))) = v90
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 208, 4))) = int32(1917)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 204, 4))) = int32(1918)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 188, 4))) = int32(1919)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 196, 4))) = int32(1920)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 228, 4))) = int32(1921)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 184, 4))) = int32(1922)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 180, 4))) = v93
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 224, 4))) = v89
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 216, 4))) = int32(1923)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 220, 4))) = int32(1924)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 176, 4))) = int32(1925)
				v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 8))) = v119
				v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = v121
				v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 128, 4)))
				if v125 == int32(2) {
					v128 = int32(8454578)
				} else {
					v128 = int32(8747774)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 136, 4))) = v128
				m.G0 = v10 + int32(32)
				return v27
			}
		} else {
			m.G0 = v10 + int32(32)
			return v27
		}
	}
}
func F_vio_peer_addr(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int64
	_ = v26
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int64
	_ = v66
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v159 int32
	_ = v159
	var v166 int64
	_ = v166
	var v169 int64
	_ = v169
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v233, v233__h uint64
	_, _ = v233, v233__h
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	v12 = m.G0
	v14 = v12 - int32(96)
	m.G0 = v14
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v16 != 0 {
		v17 = int32(1)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 2))) = uint16(v17)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = int32(16777343)
		v21 = int32(0)
		v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8818327, 0, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))) = uint16(v23)
		v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8818319, 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v26
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v21)
		v279 = v21
		m.G0 = v14 + int32(96)
		return v279
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = int32(48)
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v34 = v14 + int32(16)
		v36 = v14 + int32(12)
		v37 = m.G0
		v39 = v37 - int32(240)
		m.G0 = v39
		v43 = m.Wasix_32v1.Sock_addr_peer(m, v32, v39+int32(2))
		mBase = m.M
		v45 = v43 & int32(65535)
		if v45 != 0 {
			v46 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v45
			v203 = int32(-1)
		} else {
			v49 = int32(0)
			if v34 == v49 {
				if v34 == int32(0) {
					v203 = v49
				} else {
					v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
					if v99 != 0 {
						base.MemoryFill(m, v34, int32(0), v99)
					} else {
					}
					v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2, 1))))
					switch v102 - int32(1) {
					case 0:
						v105 = int32(1)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 112, 2))) = uint16(v105)
						v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 2))))
						v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548176, 0, 4)))
						if v109 != 0 {
							v110 = int32(65535)
							v111 = v107 & v110
							v112 = int32(8)
							v119 = (v111<<(uint(v112)%32) | int32(base.Ui32(v111)>>(uint(v112)%32))) & v110
						} else {
							v119 = v107
						}
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 114, 2))) = uint16(v119)
						v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 116, 4))) = v121
						v123 = int32(16)
						if base.Ui32(v123) <= base.Ui32(v99) {
							v126 = v123
						} else {
							v126 = v99
						}
						if v126 != 0 {
							base.MemoryCopy(m, v34, v39+int32(112), v126)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = int32(16)
						v203 = int32(0)
					case 1:
						v133 = int32(2)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 112, 2))) = uint16(v133)
						v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 2))))
						v136 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 22, 2))))
						v137 = int32(16)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 116, 4))) = v135 | v136<<(uint(v137)%32)
						v141 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 28, 2))))
						v142 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 26, 2))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 136, 4))) = v141 | v142<<(uint(v137)%32)
						v147 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 2))))
						v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548176, 0, 4)))
						if v149 != 0 {
							v150 = int32(65535)
							v151 = v147 & v150
							v152 = int32(8)
							v159 = (v151<<(uint(v152)%32) | int32(base.Ui32(v151)>>(uint(v152)%32))) & v150
						} else {
							v159 = v147
						}
						v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(14))), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(128))), 0, 8))) = v166
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 114, 2))) = uint16(v159)
						v169 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(6))), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 120, 8))) = v169
						v171 = int32(32)
						if base.Ui32(v171) <= base.Ui32(v99) {
							v174 = v171
						} else {
							v174 = v99
						}
						if v174 != 0 {
							base.MemoryCopy(m, v34, v39+int32(112), v174)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = int32(32)
						v203 = int32(0)
					case 2:
						v181 = int32(3)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 112, 2))) = uint16(v181)
						v185 = int32(2)
						v186 = v39 + int32(112) | v185
						base.MemoryCopy(m, v186, v39+int32(4), int32(108))
						v191 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 221, 1))) = uint8(v191)
						v194 = F_strlen(m, v186)
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = v194 + v185
						v203 = v191
					default:
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = int32(16)
						v200 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 2))) = uint16(v200)
						v203 = v200
					}
				}
			} else {
				v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27456900, 0, 1))))
				if v53&int32(1) != 0 {
					if v34 == int32(0) {
						v203 = v49
					} else {
						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
						if v99 != 0 {
							base.MemoryFill(m, v34, int32(0), v99)
						} else {
						}
						v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2, 1))))
						switch v102 - int32(1) {
						case 0:
							v105 = int32(1)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 112, 2))) = uint16(v105)
							v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 2))))
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548176, 0, 4)))
							if v109 != 0 {
								v110 = int32(65535)
								v111 = v107 & v110
								v112 = int32(8)
								v119 = (v111<<(uint(v112)%32) | int32(base.Ui32(v111)>>(uint(v112)%32))) & v110
							} else {
								v119 = v107
							}
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 114, 2))) = uint16(v119)
							v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 116, 4))) = v121
							v123 = int32(16)
							if base.Ui32(v123) <= base.Ui32(v99) {
								v126 = v123
							} else {
								v126 = v99
							}
							if v126 != 0 {
								base.MemoryCopy(m, v34, v39+int32(112), v126)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = int32(16)
							v203 = int32(0)
						case 1:
							v133 = int32(2)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 112, 2))) = uint16(v133)
							v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 2))))
							v136 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 22, 2))))
							v137 = int32(16)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 116, 4))) = v135 | v136<<(uint(v137)%32)
							v141 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 28, 2))))
							v142 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 26, 2))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 136, 4))) = v141 | v142<<(uint(v137)%32)
							v147 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 2))))
							v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548176, 0, 4)))
							if v149 != 0 {
								v150 = int32(65535)
								v151 = v147 & v150
								v152 = int32(8)
								v159 = (v151<<(uint(v152)%32) | int32(base.Ui32(v151)>>(uint(v152)%32))) & v150
							} else {
								v159 = v147
							}
							v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(14))), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(128))), 0, 8))) = v166
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 114, 2))) = uint16(v159)
							v169 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(6))), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 120, 8))) = v169
							v171 = int32(32)
							if base.Ui32(v171) <= base.Ui32(v99) {
								v174 = v171
							} else {
								v174 = v99
							}
							if v174 != 0 {
								base.MemoryCopy(m, v34, v39+int32(112), v174)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = int32(32)
							v203 = int32(0)
						case 2:
							v181 = int32(3)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 112, 2))) = uint16(v181)
							v185 = int32(2)
							v186 = v39 + int32(112) | v185
							base.MemoryCopy(m, v186, v39+int32(4), int32(108))
							v191 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 221, 1))) = uint8(v191)
							v194 = F_strlen(m, v186)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = v194 + v185
							v203 = v191
						default:
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = int32(16)
							v200 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 2))) = uint16(v200)
							v203 = v200
						}
					}
				} else {
					v57 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27456900, 0, 1))) = uint8(v57)
					v62 = int32(0)
					v63 = F_socket(m, v57, v57, v62)
					mBase = m.M
					if v62 <= v63 {
						v66 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 224, 8))) = v66
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 232, 8))) = v66
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 224, 4))) = int32(589824001)
						v74 = F_bind(m, v63, v39+int32(224))
						mBase = m.M
						if v74 < int32(0) {
							v77 = F___wrap_close(m, v63)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548176, 0, 4))) = int32(1)
						} else {
							v83 = F___wasi_sock_addr_local(m, v63, v39+int32(112))
							mBase = m.M
							v84 = F___wrap_close(m, v63)
							mBase = m.M
							v85 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 114, 2))))
							v93 = base.B2i32(v85 == int32(10275)) | base.B2i32(v83 != int32(0))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548176, 0, 4))) = v93
						}
					} else {
						v93 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548176, 0, 4))) = v93
					}
					v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
					if v99 != 0 {
						base.MemoryFill(m, v34, int32(0), v99)
					} else {
					}
					v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2, 1))))
					switch v102 - int32(1) {
					case 0:
						v105 = int32(1)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 112, 2))) = uint16(v105)
						v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 2))))
						v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548176, 0, 4)))
						if v109 != 0 {
							v110 = int32(65535)
							v111 = v107 & v110
							v112 = int32(8)
							v119 = (v111<<(uint(v112)%32) | int32(base.Ui32(v111)>>(uint(v112)%32))) & v110
						} else {
							v119 = v107
						}
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 114, 2))) = uint16(v119)
						v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 116, 4))) = v121
						v123 = int32(16)
						if base.Ui32(v123) <= base.Ui32(v99) {
							v126 = v123
						} else {
							v126 = v99
						}
						if v126 != 0 {
							base.MemoryCopy(m, v34, v39+int32(112), v126)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = int32(16)
						v203 = int32(0)
					case 1:
						v133 = int32(2)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 112, 2))) = uint16(v133)
						v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 2))))
						v136 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 22, 2))))
						v137 = int32(16)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 116, 4))) = v135 | v136<<(uint(v137)%32)
						v141 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 28, 2))))
						v142 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 26, 2))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 136, 4))) = v141 | v142<<(uint(v137)%32)
						v147 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 2))))
						v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548176, 0, 4)))
						if v149 != 0 {
							v150 = int32(65535)
							v151 = v147 & v150
							v152 = int32(8)
							v159 = (v151<<(uint(v152)%32) | int32(base.Ui32(v151)>>(uint(v152)%32))) & v150
						} else {
							v159 = v147
						}
						v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(14))), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(128))), 0, 8))) = v166
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 114, 2))) = uint16(v159)
						v169 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(6))), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 120, 8))) = v169
						v171 = int32(32)
						if base.Ui32(v171) <= base.Ui32(v99) {
							v174 = v171
						} else {
							v174 = v99
						}
						if v174 != 0 {
							base.MemoryCopy(m, v34, v39+int32(112), v174)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = int32(32)
						v203 = int32(0)
					case 2:
						v181 = int32(3)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 112, 2))) = uint16(v181)
						v185 = int32(2)
						v186 = v39 + int32(112) | v185
						base.MemoryCopy(m, v186, v39+int32(4), int32(108))
						v191 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 221, 1))) = uint8(v191)
						v194 = F_strlen(m, v186)
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = v194 + v185
						v203 = v191
					default:
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = int32(16)
						v200 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 2))) = uint16(v200)
						v203 = v200
					}
				}
			}
		}
		m.G0 = v39 + int32(240)
		if v203 == int32(0) {
			v213 = l0 + int32(80)
			v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
			v215 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 2))))
			switch v215 - int32(1) {
			case 0:
				if v214 == int32(0) {
				} else {
					base.MemoryCopy(m, v213, v14+int32(16), v214)
				}
			case 1:
				v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
				v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
				if v223|v224 != 0 {
					if v214 == int32(0) {
					} else {
						base.MemoryCopy(m, v213, v14+int32(16), v214)
					}
				} else {
					v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4)))
					if v226 != int32(-65536) {
						v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4)))
						if v229 != 0 {
							if v214 == int32(0) {
							} else {
								base.MemoryCopy(m, v213, v14+int32(16), v214)
							}
						} else {
							v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 39, 1))))
							if base.Ui32(v230) < base.Ui32(int32(2)) {
								if v214 == int32(0) {
								} else {
									base.MemoryCopy(m, v213, v14+int32(16), v214)
								}
							} else {
								v233, v233__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v213, int32(0), v233, v233__h)
								v236 = int32(1)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 2))) = uint16(v236)
								v238 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 18, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 82, 2))) = uint16(v238)
								v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v240
							}
						}
					} else {
						v233, v233__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v213, int32(0), v233, v233__h)
						v236 = int32(1)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 2))) = uint16(v236)
						v238 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 18, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 82, 2))) = uint16(v238)
						v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v240
					}
				}
			default:
			}
			v247 = int32(0)
			v251 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 2))))
			if v251 == int32(2) {
				v254 = int32(32)
			} else {
				v254 = v247
			}
			if v251 == int32(1) {
				v257 = int32(16)
			} else {
				v257 = v254
			}
			v262 = F_getnameinfo(m, v213, v257, l1, l3, v14-int32(-64), int32(32), int32(3))
			mBase = m.M
			v265 = m.ExcPending
			if v265 != 0 {
				return int32(0)
			} else {
				if v262 == int32(0) {
					v276 = F_strtol(m, v14-int32(-64), int32(0), int32(10))
					mBase = m.M
					v277 = m.ExcPending
					if v277 != 0 {
						return int32(0)
					} else {
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v276)
						v279 = v247
						m.G0 = v14 + int32(96)
						return v279
					}
				} else {
					v279 = int32(1)
					m.G0 = v14 + int32(96)
					return v279
				}
			}
		} else {
			v279 = int32(1)
			m.G0 = v14 + int32(96)
			return v279
		}
	}
}
func F_vio_ssl_blocking(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	v4 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v4)
	return base.B2i32(l1 == int32(0))
}
func F_vio_ssl_delete(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int64
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	if l0 != 0 {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
		if v3 == int32(4) {
			v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4)))
			if v6 != 0 {
				v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 808, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 808, 4))) = v8 | int32(256)
				v12 = F_wolfSSL_shutdown(m, v6)
				mBase = m.M
				v13 = m.ExcPending
				if v13 != 0 {
					return
				} else {
					v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
					if v15 != 0 {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8))) = int64(12884901888)
						v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16017568, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v20
						v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16017576, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v23
						v26 = F___wrap_close(m, v18)
						mBase = m.M
						if v26 != 0 {
						} else {
						}
					} else {
					}
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4)))
					if v33 != 0 {
						F_wolfSSL_free(m, v33)
						mBase = m.M
						v35 = m.ExcPending
						if v35 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4))) = int32(0)
							F_vio_delete(m, l0)
							mBase = m.M
							v39 = m.ExcPending
							if v39 != 0 {
								return
							} else {
								return
							}
						}
					} else {
						F_vio_delete(m, l0)
						mBase = m.M
						v39 = m.ExcPending
						if v39 != 0 {
							return
						} else {
							return
						}
					}
				}
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
				if v15 != 0 {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8))) = int64(12884901888)
					v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16017568, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v20
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16017576, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v23
					v26 = F___wrap_close(m, v18)
					mBase = m.M
					if v26 != 0 {
					} else {
					}
				} else {
				}
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4)))
				if v33 != 0 {
					F_wolfSSL_free(m, v33)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4))) = int32(0)
						F_vio_delete(m, l0)
						mBase = m.M
						v39 = m.ExcPending
						if v39 != 0 {
							return
						} else {
							return
						}
					}
				} else {
					F_vio_delete(m, l0)
					mBase = m.M
					v39 = m.ExcPending
					if v39 != 0 {
						return
					} else {
						return
					}
				}
			}
		} else {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4)))
			if v33 != 0 {
				F_wolfSSL_free(m, v33)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4))) = int32(0)
					F_vio_delete(m, l0)
					mBase = m.M
					v39 = m.ExcPending
					if v39 != 0 {
						return
					} else {
						return
					}
				}
			} else {
				F_vio_delete(m, l0)
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					return
				} else {
					return
				}
			}
		}
	} else {
		return
	}
}
func F_vio_timeout(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	v4 = int32(0)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	if v10 < v4 {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
		v16 = int32(base.Ui32(v13) >> (uint(int32(31)) % 32))
	} else {
		v16 = v4
	}
	if int32(2147483) < l2 {
		v18 = int32(-1)
	} else {
		v18 = l2 * int32(1000)
	}
	if l1 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = v18
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = v18
	}
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	if v21 == int32(0) {
		return
	} else {
		v24 = m.T0[v21].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, v16)
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return
		} else {
			return
		}
	}
}
