package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE6sentryC2ERS3_b(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int64
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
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
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	v4 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v4)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14-int32(12))), 0, 4)))
	v18 = l1 + v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
	if v19 == v4 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v10 + int32(16)
	return l0
L2:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168-int32(12))), 0, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v173)), 16, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(base.B2i32(v175 == int32(0)))
	goto L1
L3:
	;
	v63 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L10
	} else {
		goto L21
	}
L4:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 72, 4)))
	if v22 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	F__ZNSt3__28ios_base5clearEj(m, v18, v19|int32(4))
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L10
	} else {
		goto L20
	}
L7:
	;
	v23 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE5flushEv(m, v22)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v28 = v14
	goto L9
L9:
	;
	if l2 != 0 {
		v168 = v28
		goto L2
	} else {
		goto L12
	}
L10:
	;
	return int32(0)
L11:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v28 = v27
	goto L9
L12:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28-int32(12))), 0, 4)))
	v32 = l1 + v31
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 5, 1))))
	if v33&int32(16) == int32(0) {
		v168 = v28
		goto L2
	} else {
		goto L13
	}
L13:
	;
	v42 = F__ZNSt3__26localeC1ERKS0_(m, v10+int32(12), v32+int32(28))
	mBase = m.M
	goto L14
L14:
	;
	goto L15
L15:
	;
	v46 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v10+int32(12), int32(27464712))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v48 = int32(m.ExcTag)
	v49 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	v54 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L10
	} else {
		goto L19
	}
L18:
	;
	goto L3
L19:
	;
	{
		m.ExcTag = uint32(v48)
		m.ExcVals[0] = uint64(v49)
		m.ExcPending = 1
	}
	goto L10
L20:
	;
	goto L1
L21:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65-int32(12))), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v68)), 24, 4)))
	if v70 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v168 = v163
	goto L2
L23:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144-int32(12))), 0, 4)))
	v150 = l1 + v149
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 16, 4)))
	F__ZNSt3__28ios_base5clearEj(m, v150, v151|int32(6))
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L10
	} else {
		goto L48
	}
L24:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v144 = v139
	goto L23
L25:
	;
	goto L26
L26:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 16, 4)))
	if v80 == v81 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 16, 4)))
	if v122 != v123 {
		goto L22
	} else {
		goto L45
	}
L28:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 36, 4)))
	v85 = m.T0[v84].(func(*base.Module, int32) int32)(m, v70)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L10
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 16, 4)))
	if v89 == v90 {
		goto L35
	} else {
		goto L36
	}
L31:
	;
	if v85 == int32(-1) {
		goto L24
	} else {
		goto L32
	}
L32:
	;
	goto L30
L33:
	;
	goto L27
L34:
	;
	if base.I32_extend8_s(v97) < int32(0) {
		goto L33
	} else {
		goto L39
	}
L35:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 36, 4)))
	v94 = m.T0[v93].(func(*base.Module, int32) int32)(m, v70)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L10
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))))
	v97 = v96
	goto L34
L38:
	;
	v97 = v94
	goto L34
L39:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4)))
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+v97&int32(255)<<(uint(int32(2))%32))), 0, 1))))
	if v107&int32(1) == int32(0) {
		goto L33
	} else {
		goto L40
	}
L40:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 16, 4)))
	if v112 == v113 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 40, 4)))
	v117 = m.T0[v116].(func(*base.Module, int32) int32)(m, v70)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L10
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4))) = v112 + int32(1)
	goto L26
L44:
	;
	goto L26
L45:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 36, 4)))
	v127 = m.T0[v126].(func(*base.Module, int32) int32)(m, v70)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L10
	} else {
		goto L46
	}
L46:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v127 != int32(-1) {
		v168 = v129
		goto L2
	} else {
		goto L47
	}
L47:
	;
	v144 = v129
	goto L23
L48:
	;
	goto L22
}
func F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEErsERPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v3
	v15 = F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE6sentryC2ERS3_b(m, v8+int32(11), l0, v3)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 11, 1))))
		if v19 == int32(1) {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24-int32(12))), 0, 4)))
			v31 = F__ZNSt3__26localeC1ERKS0_(m, v8+int32(4), l0+v27+int32(28))
			mBase = m.M
			v35 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v8+int32(4), int32(27464376))
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				v52 = int32(m.ExcTag)
				v53 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v58 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
				mBase = m.M
				v59 = m.ExcPending
				if v59 != 0 {
				} else {
					{
						m.ExcTag = uint32(v52)
						m.ExcVals[0] = uint64(v53)
						m.ExcPending = 1
					}
				}
				v61 = int32(m.ExcTag)
				v62 = int64(m.ExcVals[0])
				m.ExcPending = 0
				if v61 == int32(1) {
					m.G0 = v8
					v68 = F___cxa_begin_catch(m, int32(v62))
					mBase = m.M
					v69 = m.ExcPending
					if v69 != 0 {
						return int32(0)
					} else {
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						v71 = int32(1)
						v72 = v70 | v71
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v72
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v76 = v74 - int32(12)
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
						v78 = l0 + v77
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4))) = v79 | v72
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
						v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v82)), 20, 1))))
						if v84&v71 != 0 {
							F___cxa_rethrow(m)
							mBase = m.M
							v88 = m.ExcPending
							if v88 != 0 {
								v89 = int32(m.ExcTag)
								v90 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								F___cxa_end_catch(m)
								mBase = m.M
								v94 = m.ExcPending
								if v94 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v100 = m.ExcPending
									if v100 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v89)
										m.ExcVals[0] = uint64(v90)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							F___cxa_end_catch(m)
							mBase = m.M
							v103 = m.ExcPending
							if v103 != 0 {
								return int32(0)
							} else {
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
								v116 = l0 + v115
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
								F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
								mBase = m.M
								v121 = m.ExcPending
								if v121 != 0 {
									return int32(0)
								} else {
									m.G0 = v8 + int32(16)
									return l0
								}
							}
						}
					}
				} else {
					m.ExcPending = 1
					return int32(0)
				}
			} else {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v38 = int32(12)
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37-v38)), 0, 4)))
				v41 = l0 + v40
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4)))
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 52, 4)))
				v48 = m.T0[v47].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v35, v42, int32(0), v41, v8+v38, l1)
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					v52 = int32(m.ExcTag)
					v53 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v58 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
					} else {
						{
							m.ExcTag = uint32(v52)
							m.ExcVals[0] = uint64(v53)
							m.ExcPending = 1
						}
					}
					v61 = int32(m.ExcTag)
					v62 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v61 == int32(1) {
						m.G0 = v8
						v68 = F___cxa_begin_catch(m, int32(v62))
						mBase = m.M
						v69 = m.ExcPending
						if v69 != 0 {
							return int32(0)
						} else {
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
							v71 = int32(1)
							v72 = v70 | v71
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v72
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v76 = v74 - int32(12)
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
							v78 = l0 + v77
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4))) = v79 | v72
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
							v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v82)), 20, 1))))
							if v84&v71 != 0 {
								F___cxa_rethrow(m)
								mBase = m.M
								v88 = m.ExcPending
								if v88 != 0 {
									v89 = int32(m.ExcTag)
									v90 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									F___cxa_end_catch(m)
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v100 = m.ExcPending
										if v100 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v89)
											m.ExcVals[0] = uint64(v90)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v103 = m.ExcPending
								if v103 != 0 {
									return int32(0)
								} else {
									v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
									v116 = l0 + v115
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
									F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
									mBase = m.M
									v121 = m.ExcPending
									if v121 != 0 {
										return int32(0)
									} else {
										m.G0 = v8 + int32(16)
										return l0
									}
								}
							}
						}
					} else {
						m.ExcPending = 1
						return int32(0)
					}
				} else {
					v107 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
					mBase = m.M
					v108 = m.ExcPending
					if v108 != 0 {
						return int32(0)
					} else {
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
						v116 = l0 + v115
						v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
						mBase = m.M
						v121 = m.ExcPending
						if v121 != 0 {
							return int32(0)
						} else {
							m.G0 = v8 + int32(16)
							return l0
						}
					}
				}
			}
		} else {
			m.G0 = v8 + int32(16)
			return l0
		}
	}
}
func F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEErsERj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v3
	v15 = F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE6sentryC2ERS3_b(m, v8+int32(11), l0, v3)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 11, 1))))
		if v19 == int32(1) {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24-int32(12))), 0, 4)))
			v31 = F__ZNSt3__26localeC1ERKS0_(m, v8+int32(4), l0+v27+int32(28))
			mBase = m.M
			v35 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v8+int32(4), int32(27464376))
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				v52 = int32(m.ExcTag)
				v53 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v58 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
				mBase = m.M
				v59 = m.ExcPending
				if v59 != 0 {
				} else {
					{
						m.ExcTag = uint32(v52)
						m.ExcVals[0] = uint64(v53)
						m.ExcPending = 1
					}
				}
				v61 = int32(m.ExcTag)
				v62 = int64(m.ExcVals[0])
				m.ExcPending = 0
				if v61 == int32(1) {
					m.G0 = v8
					v68 = F___cxa_begin_catch(m, int32(v62))
					mBase = m.M
					v69 = m.ExcPending
					if v69 != 0 {
						return int32(0)
					} else {
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						v71 = int32(1)
						v72 = v70 | v71
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v72
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v76 = v74 - int32(12)
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
						v78 = l0 + v77
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4))) = v79 | v72
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
						v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v82)), 20, 1))))
						if v84&v71 != 0 {
							F___cxa_rethrow(m)
							mBase = m.M
							v88 = m.ExcPending
							if v88 != 0 {
								v89 = int32(m.ExcTag)
								v90 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								F___cxa_end_catch(m)
								mBase = m.M
								v94 = m.ExcPending
								if v94 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v100 = m.ExcPending
									if v100 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v89)
										m.ExcVals[0] = uint64(v90)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							F___cxa_end_catch(m)
							mBase = m.M
							v103 = m.ExcPending
							if v103 != 0 {
								return int32(0)
							} else {
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
								v116 = l0 + v115
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
								F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
								mBase = m.M
								v121 = m.ExcPending
								if v121 != 0 {
									return int32(0)
								} else {
									m.G0 = v8 + int32(16)
									return l0
								}
							}
						}
					}
				} else {
					m.ExcPending = 1
					return int32(0)
				}
			} else {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v38 = int32(12)
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37-v38)), 0, 4)))
				v41 = l0 + v40
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4)))
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 28, 4)))
				v48 = m.T0[v47].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v35, v42, int32(0), v41, v8+v38, l1)
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					v52 = int32(m.ExcTag)
					v53 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v58 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
					} else {
						{
							m.ExcTag = uint32(v52)
							m.ExcVals[0] = uint64(v53)
							m.ExcPending = 1
						}
					}
					v61 = int32(m.ExcTag)
					v62 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v61 == int32(1) {
						m.G0 = v8
						v68 = F___cxa_begin_catch(m, int32(v62))
						mBase = m.M
						v69 = m.ExcPending
						if v69 != 0 {
							return int32(0)
						} else {
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
							v71 = int32(1)
							v72 = v70 | v71
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v72
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v76 = v74 - int32(12)
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
							v78 = l0 + v77
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4))) = v79 | v72
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
							v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v82)), 20, 1))))
							if v84&v71 != 0 {
								F___cxa_rethrow(m)
								mBase = m.M
								v88 = m.ExcPending
								if v88 != 0 {
									v89 = int32(m.ExcTag)
									v90 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									F___cxa_end_catch(m)
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v100 = m.ExcPending
										if v100 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v89)
											m.ExcVals[0] = uint64(v90)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v103 = m.ExcPending
								if v103 != 0 {
									return int32(0)
								} else {
									v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
									v116 = l0 + v115
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
									F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
									mBase = m.M
									v121 = m.ExcPending
									if v121 != 0 {
										return int32(0)
									} else {
										m.G0 = v8 + int32(16)
										return l0
									}
								}
							}
						}
					} else {
						m.ExcPending = 1
						return int32(0)
					}
				} else {
					v107 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
					mBase = m.M
					v108 = m.ExcPending
					if v108 != 0 {
						return int32(0)
					} else {
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
						v116 = l0 + v115
						v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
						mBase = m.M
						v121 = m.ExcPending
						if v121 != 0 {
							return int32(0)
						} else {
							m.G0 = v8 + int32(16)
							return l0
						}
					}
				}
			}
		} else {
			m.G0 = v8 + int32(16)
			return l0
		}
	}
}
func F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEErsERx(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v3
	v15 = F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE6sentryC2ERS3_b(m, v8+int32(11), l0, v3)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 11, 1))))
		if v19 == int32(1) {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24-int32(12))), 0, 4)))
			v31 = F__ZNSt3__26localeC1ERKS0_(m, v8+int32(4), l0+v27+int32(28))
			mBase = m.M
			v35 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v8+int32(4), int32(27464376))
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				v52 = int32(m.ExcTag)
				v53 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v58 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
				mBase = m.M
				v59 = m.ExcPending
				if v59 != 0 {
				} else {
					{
						m.ExcTag = uint32(v52)
						m.ExcVals[0] = uint64(v53)
						m.ExcPending = 1
					}
				}
				v61 = int32(m.ExcTag)
				v62 = int64(m.ExcVals[0])
				m.ExcPending = 0
				if v61 == int32(1) {
					m.G0 = v8
					v68 = F___cxa_begin_catch(m, int32(v62))
					mBase = m.M
					v69 = m.ExcPending
					if v69 != 0 {
						return int32(0)
					} else {
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						v71 = int32(1)
						v72 = v70 | v71
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v72
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v76 = v74 - int32(12)
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
						v78 = l0 + v77
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4))) = v79 | v72
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
						v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v82)), 20, 1))))
						if v84&v71 != 0 {
							F___cxa_rethrow(m)
							mBase = m.M
							v88 = m.ExcPending
							if v88 != 0 {
								v89 = int32(m.ExcTag)
								v90 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								F___cxa_end_catch(m)
								mBase = m.M
								v94 = m.ExcPending
								if v94 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v100 = m.ExcPending
									if v100 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v89)
										m.ExcVals[0] = uint64(v90)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							F___cxa_end_catch(m)
							mBase = m.M
							v103 = m.ExcPending
							if v103 != 0 {
								return int32(0)
							} else {
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
								v116 = l0 + v115
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
								F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
								mBase = m.M
								v121 = m.ExcPending
								if v121 != 0 {
									return int32(0)
								} else {
									m.G0 = v8 + int32(16)
									return l0
								}
							}
						}
					}
				} else {
					m.ExcPending = 1
					return int32(0)
				}
			} else {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v38 = int32(12)
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37-v38)), 0, 4)))
				v41 = l0 + v40
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4)))
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 20, 4)))
				v48 = m.T0[v47].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v35, v42, int32(0), v41, v8+v38, l1)
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					v52 = int32(m.ExcTag)
					v53 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v58 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
					} else {
						{
							m.ExcTag = uint32(v52)
							m.ExcVals[0] = uint64(v53)
							m.ExcPending = 1
						}
					}
					v61 = int32(m.ExcTag)
					v62 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v61 == int32(1) {
						m.G0 = v8
						v68 = F___cxa_begin_catch(m, int32(v62))
						mBase = m.M
						v69 = m.ExcPending
						if v69 != 0 {
							return int32(0)
						} else {
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
							v71 = int32(1)
							v72 = v70 | v71
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v72
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v76 = v74 - int32(12)
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
							v78 = l0 + v77
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4))) = v79 | v72
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
							v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v82)), 20, 1))))
							if v84&v71 != 0 {
								F___cxa_rethrow(m)
								mBase = m.M
								v88 = m.ExcPending
								if v88 != 0 {
									v89 = int32(m.ExcTag)
									v90 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									F___cxa_end_catch(m)
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v100 = m.ExcPending
										if v100 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v89)
											m.ExcVals[0] = uint64(v90)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v103 = m.ExcPending
								if v103 != 0 {
									return int32(0)
								} else {
									v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
									v116 = l0 + v115
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
									F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
									mBase = m.M
									v121 = m.ExcPending
									if v121 != 0 {
										return int32(0)
									} else {
										m.G0 = v8 + int32(16)
										return l0
									}
								}
							}
						}
					} else {
						m.ExcPending = 1
						return int32(0)
					}
				} else {
					v107 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
					mBase = m.M
					v108 = m.ExcPending
					if v108 != 0 {
						return int32(0)
					} else {
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
						v116 = l0 + v115
						v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
						mBase = m.M
						v121 = m.ExcPending
						if v121 != 0 {
							return int32(0)
						} else {
							m.G0 = v8 + int32(16)
							return l0
						}
					}
				}
			}
		} else {
			m.G0 = v8 + int32(16)
			return l0
		}
	}
}
func F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE5tellgEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int64
	_ = v38
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int64
	_ = v64
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int64
	_ = v79
	var v85 int64
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
	v17 = F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b(m, v8+int32(31), l1, int32(1))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return
	} else {
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 31, 1))))
		if v19 == int32(1) {
			v22 = int32(8)
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24-int32(12))), 0, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v27)), 24, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 4)))
			m.T0[v34].(func(*base.Module, int32, int32, int64, int32, int32))(m, v8+v22, v29, int64(0), int32(1), v22)
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				v37 = int32(m.ExcTag)
				v38 = int64(m.ExcVals[0])
				m.ExcPending = 0
				if v37 == int32(1) {
					m.G0 = v8
					v44 = F___cxa_begin_catch(m, int32(v38))
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						return
					} else {
						v46 = int32(1)
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v49 = v47 - int32(12)
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
						v51 = l1 + v50
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 16, 4))) = v52 | v46
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
						v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v56)), 20, 1))))
						if v58&v46 != 0 {
							F___cxa_rethrow(m)
							mBase = m.M
							v62 = m.ExcPending
							if v62 != 0 {
								v63 = int32(m.ExcTag)
								v64 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								F___cxa_end_catch(m)
								mBase = m.M
								v68 = m.ExcPending
								if v68 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v74 = m.ExcPending
									if v74 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v63)
										m.ExcVals[0] = uint64(v64)
										m.ExcPending = 1
									}
									return
								}
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							F___cxa_end_catch(m)
							mBase = m.M
							v77 = m.ExcPending
							if v77 != 0 {
								return
							} else {
								v88 = v46
								v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91-int32(12))), 0, 4)))
								v95 = l1 + v94
								v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 16, 4)))
								F__ZNSt3__28ios_base5clearEj(m, v95, v96|v88)
								mBase = m.M
								v99 = m.ExcPending
								if v99 != 0 {
									return
								} else {
									m.G0 = v8 + int32(32)
									return
								}
							}
						}
					}
				} else {
					m.ExcPending = 1
					return
				}
			} else {
				v79 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v79
				v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(16))), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(8))), 0, 8))) = v85
				v88 = int32(0)
				v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91-int32(12))), 0, 4)))
				v95 = l1 + v94
				v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 16, 4)))
				F__ZNSt3__28ios_base5clearEj(m, v95, v96|v88)
				mBase = m.M
				v99 = m.ExcPending
				if v99 != 0 {
					return
				} else {
					m.G0 = v8 + int32(32)
					return
				}
			}
		} else {
			m.G0 = v8 + int32(32)
			return
		}
	}
}
func F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int64
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	v4 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v4)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14-int32(12))), 0, 4)))
	v18 = l1 + v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
	if v19 == v4 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v10 + int32(16)
	return l0
L2:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155-int32(12))), 0, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v161)), 16, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(base.B2i32(v163 == int32(0)))
	goto L1
L3:
	;
	v63 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L10
	} else {
		goto L21
	}
L4:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 72, 4)))
	if v22 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	F__ZNSt3__28ios_base5clearEj(m, v18, v19|int32(4))
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L10
	} else {
		goto L20
	}
L7:
	;
	v23 = F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE5flushEv(m, v22)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v28 = v14
	goto L9
L9:
	;
	if l2 != 0 {
		v155 = v28
		goto L2
	} else {
		goto L12
	}
L10:
	;
	return int32(0)
L11:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v28 = v27
	goto L9
L12:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28-int32(12))), 0, 4)))
	v32 = l1 + v31
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 5, 1))))
	if v33&int32(16) == int32(0) {
		v155 = v28
		goto L2
	} else {
		goto L13
	}
L13:
	;
	v42 = F__ZNSt3__26localeC1ERKS0_(m, v10+int32(12), v32+int32(28))
	mBase = m.M
	goto L14
L14:
	;
	goto L15
L15:
	;
	v46 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v10+int32(12), int32(27464704))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v48 = int32(m.ExcTag)
	v49 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	v54 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L10
	} else {
		goto L19
	}
L18:
	;
	goto L3
L19:
	;
	{
		m.ExcTag = uint32(v48)
		m.ExcVals[0] = uint64(v49)
		m.ExcPending = 1
	}
	goto L10
L20:
	;
	goto L1
L21:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65-int32(12))), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v68)), 24, 4)))
	if v70 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138-int32(12))), 0, 4)))
	v145 = l1 + v144
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 16, 4)))
	F__ZNSt3__28ios_base5clearEj(m, v145, v146|int32(6))
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L10
	} else {
		goto L51
	}
L23:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v131 != int32(-1) {
		v155 = v132
		goto L2
	} else {
		goto L50
	}
L24:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	v131 = v130
	goto L23
L25:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v138 = v129
	goto L22
L26:
	;
	goto L27
L27:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 16, 4)))
	if v80 == v81 {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 16, 4)))
	if v115 != v116 {
		goto L24
	} else {
		goto L48
	}
L29:
	;
	if v88 == int32(-1) {
		goto L25
	} else {
		goto L34
	}
L30:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 36, 4)))
	v85 = m.T0[v84].(func(*base.Module, int32) int32)(m, v70)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L10
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	v88 = v87
	goto L29
L33:
	;
	v88 = v85
	goto L29
L34:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 16, 4)))
	if v92 == v93 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 12, 4)))
	v103 = m.T0[v102].(func(*base.Module, int32, int32, int32) int32)(m, v46, int32(1), v100)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L10
	} else {
		goto L40
	}
L36:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 36, 4)))
	v97 = m.T0[v96].(func(*base.Module, int32) int32)(m, v70)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L10
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	v100 = v99
	goto L35
L39:
	;
	v100 = v97
	goto L35
L40:
	;
	if v103 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 16, 4)))
	if v105 == v106 {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	goto L43
L43:
	;
	goto L28
L44:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 40, 4)))
	v110 = m.T0[v109].(func(*base.Module, int32) int32)(m, v70)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L10
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4))) = v105 + int32(4)
	goto L27
L47:
	;
	goto L27
L48:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 36, 4)))
	v120 = m.T0[v119].(func(*base.Module, int32) int32)(m, v70)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L10
	} else {
		goto L49
	}
L49:
	;
	v131 = v120
	goto L23
L50:
	;
	v138 = v132
	goto L22
L51:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v155 = v151
	goto L2
}
func F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEErsERl(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v3
	v15 = F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b(m, v8+int32(11), l0, v3)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 11, 1))))
		if v19 == int32(1) {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24-int32(12))), 0, 4)))
			v31 = F__ZNSt3__26localeC1ERKS0_(m, v8+int32(4), l0+v27+int32(28))
			mBase = m.M
			v35 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v8+int32(4), int32(27464384))
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				v52 = int32(m.ExcTag)
				v53 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v58 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
				mBase = m.M
				v59 = m.ExcPending
				if v59 != 0 {
				} else {
					{
						m.ExcTag = uint32(v52)
						m.ExcVals[0] = uint64(v53)
						m.ExcPending = 1
					}
				}
				v61 = int32(m.ExcTag)
				v62 = int64(m.ExcVals[0])
				m.ExcPending = 0
				if v61 == int32(1) {
					m.G0 = v8
					v68 = F___cxa_begin_catch(m, int32(v62))
					mBase = m.M
					v69 = m.ExcPending
					if v69 != 0 {
						return int32(0)
					} else {
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						v71 = int32(1)
						v72 = v70 | v71
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v72
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v76 = v74 - int32(12)
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
						v78 = l0 + v77
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4))) = v79 | v72
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
						v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v82)), 20, 1))))
						if v84&v71 != 0 {
							F___cxa_rethrow(m)
							mBase = m.M
							v88 = m.ExcPending
							if v88 != 0 {
								v89 = int32(m.ExcTag)
								v90 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								F___cxa_end_catch(m)
								mBase = m.M
								v94 = m.ExcPending
								if v94 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v100 = m.ExcPending
									if v100 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v89)
										m.ExcVals[0] = uint64(v90)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							F___cxa_end_catch(m)
							mBase = m.M
							v103 = m.ExcPending
							if v103 != 0 {
								return int32(0)
							} else {
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
								v116 = l0 + v115
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
								F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
								mBase = m.M
								v121 = m.ExcPending
								if v121 != 0 {
									return int32(0)
								} else {
									m.G0 = v8 + int32(16)
									return l0
								}
							}
						}
					}
				} else {
					m.ExcPending = 1
					return int32(0)
				}
			} else {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v38 = int32(12)
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37-v38)), 0, 4)))
				v41 = l0 + v40
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4)))
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 4)))
				v48 = m.T0[v47].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v35, v42, int32(0), v41, v8+v38, l1)
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					v52 = int32(m.ExcTag)
					v53 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v58 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
					} else {
						{
							m.ExcTag = uint32(v52)
							m.ExcVals[0] = uint64(v53)
							m.ExcPending = 1
						}
					}
					v61 = int32(m.ExcTag)
					v62 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v61 == int32(1) {
						m.G0 = v8
						v68 = F___cxa_begin_catch(m, int32(v62))
						mBase = m.M
						v69 = m.ExcPending
						if v69 != 0 {
							return int32(0)
						} else {
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
							v71 = int32(1)
							v72 = v70 | v71
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v72
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v76 = v74 - int32(12)
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
							v78 = l0 + v77
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4))) = v79 | v72
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
							v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v82)), 20, 1))))
							if v84&v71 != 0 {
								F___cxa_rethrow(m)
								mBase = m.M
								v88 = m.ExcPending
								if v88 != 0 {
									v89 = int32(m.ExcTag)
									v90 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									F___cxa_end_catch(m)
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v100 = m.ExcPending
										if v100 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v89)
											m.ExcVals[0] = uint64(v90)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v103 = m.ExcPending
								if v103 != 0 {
									return int32(0)
								} else {
									v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
									v116 = l0 + v115
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
									F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
									mBase = m.M
									v121 = m.ExcPending
									if v121 != 0 {
										return int32(0)
									} else {
										m.G0 = v8 + int32(16)
										return l0
									}
								}
							}
						}
					} else {
						m.ExcPending = 1
						return int32(0)
					}
				} else {
					v107 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
					mBase = m.M
					v108 = m.ExcPending
					if v108 != 0 {
						return int32(0)
					} else {
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
						v116 = l0 + v115
						v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
						mBase = m.M
						v121 = m.ExcPending
						if v121 != 0 {
							return int32(0)
						} else {
							m.G0 = v8 + int32(16)
							return l0
						}
					}
				}
			}
		} else {
			m.G0 = v8 + int32(16)
			return l0
		}
	}
}
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100IsEERS3_T_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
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
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int64
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v123 int64
	_ = v123
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v137 int64
	_ = v137
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int64
	_ = v155
	var v159 int32
	_ = v159
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v15 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryC1ERS3_(m, v11+int32(4), l0)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		v136 = int32(m.ExcTag)
		v137 = int64(m.ExcVals[0])
		m.ExcPending = 0
		if v136 == int32(1) {
			m.G0 = v11
			v143 = F___cxa_begin_catch(m, int32(v137))
			mBase = m.M
			v146 = m.ExcPending
			if v146 != 0 {
				return int32(0)
			} else {
				v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147-int32(12))), 0, 4)))
				F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v150)
				mBase = m.M
				v153 = m.ExcPending
				if v153 != 0 {
					v154 = int32(m.ExcTag)
					v155 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v11
					F___cxa_end_catch(m)
					mBase = m.M
					v159 = m.ExcPending
					if v159 != 0 {
						m.ExcPending = 0
						m.G0 = v11
						F__ZSt9terminatev(m)
						mBase = m.M
						v165 = m.ExcPending
						if v165 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v154)
							m.ExcVals[0] = uint64(v155)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					F___cxa_end_catch(m)
					mBase = m.M
					v168 = m.ExcPending
					if v168 != 0 {
						return int32(0)
					} else {
						m.G0 = v11 + int32(16)
						return l0
					}
				}
			}
		} else {
			m.ExcPending = 1
			return int32(0)
		}
	} else {
		v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 1))))
		if v17 != int32(1) {
			v177 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v11+int32(4))
			mBase = m.M
			v178 = m.ExcPending
			if v178 != 0 {
				return int32(0)
			} else {
				m.G0 = v11 + int32(16)
				return l0
			}
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20-int32(12))), 0, 4)))
			v24 = l0 + v23
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
			v30 = F__ZNSt3__26localeC1ERKS0_(m, v11+int32(12), v24+int32(28))
			mBase = m.M
			v34 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v11+int32(12), int32(27464392))
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				v36 = int32(m.ExcTag)
				v37 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v11
				v42 = F__ZNSt3__26localeD1Ev(m, v11+int32(12))
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
				} else {
					{
						m.ExcTag = uint32(v36)
						m.ExcVals[0] = uint64(v37)
						m.ExcPending = 1
					}
				}
				v122 = int32(m.ExcTag)
				v123 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v11
				v128 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v11+int32(4))
				mBase = m.M
				v129 = m.ExcPending
				if v129 != 0 {
				} else {
					{
						m.ExcTag = uint32(v122)
						m.ExcVals[0] = uint64(v123)
						m.ExcPending = 1
					}
				}
				v136 = int32(m.ExcTag)
				v137 = int64(m.ExcVals[0])
				m.ExcPending = 0
				if v136 == int32(1) {
					m.G0 = v11
					v143 = F___cxa_begin_catch(m, int32(v137))
					mBase = m.M
					v146 = m.ExcPending
					if v146 != 0 {
						return int32(0)
					} else {
						v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147-int32(12))), 0, 4)))
						F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v150)
						mBase = m.M
						v153 = m.ExcPending
						if v153 != 0 {
							v154 = int32(m.ExcTag)
							v155 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v11
							F___cxa_end_catch(m)
							mBase = m.M
							v159 = m.ExcPending
							if v159 != 0 {
								m.ExcPending = 0
								m.G0 = v11
								F__ZSt9terminatev(m)
								mBase = m.M
								v165 = m.ExcPending
								if v165 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v154)
									m.ExcVals[0] = uint64(v155)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							F___cxa_end_catch(m)
							mBase = m.M
							v168 = m.ExcPending
							if v168 != 0 {
								return int32(0)
							} else {
								m.G0 = v11 + int32(16)
								return l0
							}
						}
					}
				} else {
					m.ExcPending = 1
					return int32(0)
				}
			} else {
				v47 = F__ZNSt3__26localeD1Ev(m, v11+int32(12))
				mBase = m.M
				v48 = m.ExcPending
				if v48 != 0 {
					v122 = int32(m.ExcTag)
					v123 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v11
					v128 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v11+int32(4))
					mBase = m.M
					v129 = m.ExcPending
					if v129 != 0 {
					} else {
						{
							m.ExcTag = uint32(v122)
							m.ExcVals[0] = uint64(v123)
							m.ExcPending = 1
						}
					}
					v136 = int32(m.ExcTag)
					v137 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v136 == int32(1) {
						m.G0 = v11
						v143 = F___cxa_begin_catch(m, int32(v137))
						mBase = m.M
						v146 = m.ExcPending
						if v146 != 0 {
							return int32(0)
						} else {
							v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147-int32(12))), 0, 4)))
							F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v150)
							mBase = m.M
							v153 = m.ExcPending
							if v153 != 0 {
								v154 = int32(m.ExcTag)
								v155 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v11
								F___cxa_end_catch(m)
								mBase = m.M
								v159 = m.ExcPending
								if v159 != 0 {
									m.ExcPending = 0
									m.G0 = v11
									F__ZSt9terminatev(m)
									mBase = m.M
									v165 = m.ExcPending
									if v165 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v154)
										m.ExcVals[0] = uint64(v155)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v168 = m.ExcPending
								if v168 != 0 {
									return int32(0)
								} else {
									m.G0 = v11 + int32(16)
									return l0
								}
							}
						}
					} else {
						m.ExcPending = 1
						return int32(0)
					}
				} else {
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49-int32(12))), 0, 4)))
					v53 = l0 + v52
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 24, 4)))
					v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 80, 1))))
					if v55 == int32(1) {
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 76, 4)))
						v91 = v58
						v96 = v25 & int32(74)
						if base.B2i32(v96 != int32(64))&base.B2i32(v96 != int32(8)) != 0 {
							v102 = l1
						} else {
							v102 = l1 & int32(65535)
						}
						v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
						v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 16, 4)))
						v105 = m.T0[v104].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v34, v54, v53, base.I32_extend8_s(v91), v102)
						mBase = m.M
						v106 = m.ExcPending
						if v106 != 0 {
							v122 = int32(m.ExcTag)
							v123 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v11
							v128 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v11+int32(4))
							mBase = m.M
							v129 = m.ExcPending
							if v129 != 0 {
							} else {
								{
									m.ExcTag = uint32(v122)
									m.ExcVals[0] = uint64(v123)
									m.ExcPending = 1
								}
							}
							v136 = int32(m.ExcTag)
							v137 = int64(m.ExcVals[0])
							m.ExcPending = 0
							if v136 == int32(1) {
								m.G0 = v11
								v143 = F___cxa_begin_catch(m, int32(v137))
								mBase = m.M
								v146 = m.ExcPending
								if v146 != 0 {
									return int32(0)
								} else {
									v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147-int32(12))), 0, 4)))
									F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v150)
									mBase = m.M
									v153 = m.ExcPending
									if v153 != 0 {
										v154 = int32(m.ExcTag)
										v155 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v11
										F___cxa_end_catch(m)
										mBase = m.M
										v159 = m.ExcPending
										if v159 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v165 = m.ExcPending
											if v165 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v154)
												m.ExcVals[0] = uint64(v155)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										F___cxa_end_catch(m)
										mBase = m.M
										v168 = m.ExcPending
										if v168 != 0 {
											return int32(0)
										} else {
											m.G0 = v11 + int32(16)
											return l0
										}
									}
								}
							} else {
								m.ExcPending = 1
								return int32(0)
							}
						} else {
							if v105 != 0 {
								v177 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v11+int32(4))
								mBase = m.M
								v178 = m.ExcPending
								if v178 != 0 {
									return int32(0)
								} else {
									m.G0 = v11 + int32(16)
									return l0
								}
							} else {
								v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107-int32(12))), 0, 4)))
								v111 = l0 + v110
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 16, 4)))
								F__ZNSt3__28ios_base5clearEj(m, v111, v112|int32(5))
								mBase = m.M
								v116 = m.ExcPending
								if v116 != 0 {
									v122 = int32(m.ExcTag)
									v123 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v11
									v128 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v11+int32(4))
									mBase = m.M
									v129 = m.ExcPending
									if v129 != 0 {
									} else {
										{
											m.ExcTag = uint32(v122)
											m.ExcVals[0] = uint64(v123)
											m.ExcPending = 1
										}
									}
									v136 = int32(m.ExcTag)
									v137 = int64(m.ExcVals[0])
									m.ExcPending = 0
									if v136 == int32(1) {
										m.G0 = v11
										v143 = F___cxa_begin_catch(m, int32(v137))
										mBase = m.M
										v146 = m.ExcPending
										if v146 != 0 {
											return int32(0)
										} else {
											v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147-int32(12))), 0, 4)))
											F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v150)
											mBase = m.M
											v153 = m.ExcPending
											if v153 != 0 {
												v154 = int32(m.ExcTag)
												v155 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v11
												F___cxa_end_catch(m)
												mBase = m.M
												v159 = m.ExcPending
												if v159 != 0 {
													m.ExcPending = 0
													m.G0 = v11
													F__ZSt9terminatev(m)
													mBase = m.M
													v165 = m.ExcPending
													if v165 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v154)
														m.ExcVals[0] = uint64(v155)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												F___cxa_end_catch(m)
												mBase = m.M
												v168 = m.ExcPending
												if v168 != 0 {
													return int32(0)
												} else {
													m.G0 = v11 + int32(16)
													return l0
												}
											}
										}
									} else {
										m.ExcPending = 1
										return int32(0)
									}
								} else {
									v177 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v11+int32(4))
									mBase = m.M
									v178 = m.ExcPending
									if v178 != 0 {
										return int32(0)
									} else {
										m.G0 = v11 + int32(16)
										return l0
									}
								}
							}
						}
					} else {
						v63 = F__ZNSt3__26localeC1ERKS0_(m, v11+int32(12), v53+int32(28))
						mBase = m.M
						v67 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v11+int32(12), int32(27464712))
						mBase = m.M
						v68 = m.ExcPending
						if v68 != 0 {
							v75 = int32(m.ExcTag)
							v76 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v11
							v81 = F__ZNSt3__26localeD1Ev(m, v11+int32(12))
							mBase = m.M
							v82 = m.ExcPending
							if v82 != 0 {
							} else {
								{
									m.ExcTag = uint32(v75)
									m.ExcVals[0] = uint64(v76)
									m.ExcPending = 1
								}
							}
							v122 = int32(m.ExcTag)
							v123 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v11
							v128 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v11+int32(4))
							mBase = m.M
							v129 = m.ExcPending
							if v129 != 0 {
							} else {
								{
									m.ExcTag = uint32(v122)
									m.ExcVals[0] = uint64(v123)
									m.ExcPending = 1
								}
							}
							v136 = int32(m.ExcTag)
							v137 = int64(m.ExcVals[0])
							m.ExcPending = 0
							if v136 == int32(1) {
								m.G0 = v11
								v143 = F___cxa_begin_catch(m, int32(v137))
								mBase = m.M
								v146 = m.ExcPending
								if v146 != 0 {
									return int32(0)
								} else {
									v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147-int32(12))), 0, 4)))
									F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v150)
									mBase = m.M
									v153 = m.ExcPending
									if v153 != 0 {
										v154 = int32(m.ExcTag)
										v155 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v11
										F___cxa_end_catch(m)
										mBase = m.M
										v159 = m.ExcPending
										if v159 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v165 = m.ExcPending
											if v165 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v154)
												m.ExcVals[0] = uint64(v155)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										F___cxa_end_catch(m)
										mBase = m.M
										v168 = m.ExcPending
										if v168 != 0 {
											return int32(0)
										} else {
											m.G0 = v11 + int32(16)
											return l0
										}
									}
								}
							} else {
								m.ExcPending = 1
								return int32(0)
							}
						} else {
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 28, 4)))
							v72 = m.T0[v71].(func(*base.Module, int32, int32) int32)(m, v67, int32(32))
							mBase = m.M
							v73 = m.ExcPending
							if v73 != 0 {
								v75 = int32(m.ExcTag)
								v76 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v11
								v81 = F__ZNSt3__26localeD1Ev(m, v11+int32(12))
								mBase = m.M
								v82 = m.ExcPending
								if v82 != 0 {
								} else {
									{
										m.ExcTag = uint32(v75)
										m.ExcVals[0] = uint64(v76)
										m.ExcPending = 1
									}
								}
								v122 = int32(m.ExcTag)
								v123 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v11
								v128 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v11+int32(4))
								mBase = m.M
								v129 = m.ExcPending
								if v129 != 0 {
								} else {
									{
										m.ExcTag = uint32(v122)
										m.ExcVals[0] = uint64(v123)
										m.ExcPending = 1
									}
								}
								v136 = int32(m.ExcTag)
								v137 = int64(m.ExcVals[0])
								m.ExcPending = 0
								if v136 == int32(1) {
									m.G0 = v11
									v143 = F___cxa_begin_catch(m, int32(v137))
									mBase = m.M
									v146 = m.ExcPending
									if v146 != 0 {
										return int32(0)
									} else {
										v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147-int32(12))), 0, 4)))
										F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v150)
										mBase = m.M
										v153 = m.ExcPending
										if v153 != 0 {
											v154 = int32(m.ExcTag)
											v155 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v11
											F___cxa_end_catch(m)
											mBase = m.M
											v159 = m.ExcPending
											if v159 != 0 {
												m.ExcPending = 0
												m.G0 = v11
												F__ZSt9terminatev(m)
												mBase = m.M
												v165 = m.ExcPending
												if v165 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v154)
													m.ExcVals[0] = uint64(v155)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											F___cxa_end_catch(m)
											mBase = m.M
											v168 = m.ExcPending
											if v168 != 0 {
												return int32(0)
											} else {
												m.G0 = v11 + int32(16)
												return l0
											}
										}
									}
								} else {
									m.ExcPending = 1
									return int32(0)
								}
							} else {
								v86 = F__ZNSt3__26localeD1Ev(m, v11+int32(12))
								mBase = m.M
								v87 = m.ExcPending
								if v87 != 0 {
									v122 = int32(m.ExcTag)
									v123 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v11
									v128 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v11+int32(4))
									mBase = m.M
									v129 = m.ExcPending
									if v129 != 0 {
									} else {
										{
											m.ExcTag = uint32(v122)
											m.ExcVals[0] = uint64(v123)
											m.ExcPending = 1
										}
									}
									v136 = int32(m.ExcTag)
									v137 = int64(m.ExcVals[0])
									m.ExcPending = 0
									if v136 == int32(1) {
										m.G0 = v11
										v143 = F___cxa_begin_catch(m, int32(v137))
										mBase = m.M
										v146 = m.ExcPending
										if v146 != 0 {
											return int32(0)
										} else {
											v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147-int32(12))), 0, 4)))
											F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v150)
											mBase = m.M
											v153 = m.ExcPending
											if v153 != 0 {
												v154 = int32(m.ExcTag)
												v155 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v11
												F___cxa_end_catch(m)
												mBase = m.M
												v159 = m.ExcPending
												if v159 != 0 {
													m.ExcPending = 0
													m.G0 = v11
													F__ZSt9terminatev(m)
													mBase = m.M
													v165 = m.ExcPending
													if v165 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v154)
														m.ExcVals[0] = uint64(v155)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												F___cxa_end_catch(m)
												mBase = m.M
												v168 = m.ExcPending
												if v168 != 0 {
													return int32(0)
												} else {
													m.G0 = v11 + int32(16)
													return l0
												}
											}
										}
									} else {
										m.ExcPending = 1
										return int32(0)
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 76, 4))) = v72
									v89 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 80, 1))) = uint8(v89)
									v91 = v72
									v96 = v25 & int32(74)
									if base.B2i32(v96 != int32(64))&base.B2i32(v96 != int32(8)) != 0 {
										v102 = l1
									} else {
										v102 = l1 & int32(65535)
									}
									v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
									v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 16, 4)))
									v105 = m.T0[v104].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v34, v54, v53, base.I32_extend8_s(v91), v102)
									mBase = m.M
									v106 = m.ExcPending
									if v106 != 0 {
										v122 = int32(m.ExcTag)
										v123 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v11
										v128 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v11+int32(4))
										mBase = m.M
										v129 = m.ExcPending
										if v129 != 0 {
										} else {
											{
												m.ExcTag = uint32(v122)
												m.ExcVals[0] = uint64(v123)
												m.ExcPending = 1
											}
										}
										v136 = int32(m.ExcTag)
										v137 = int64(m.ExcVals[0])
										m.ExcPending = 0
										if v136 == int32(1) {
											m.G0 = v11
											v143 = F___cxa_begin_catch(m, int32(v137))
											mBase = m.M
											v146 = m.ExcPending
											if v146 != 0 {
												return int32(0)
											} else {
												v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147-int32(12))), 0, 4)))
												F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v150)
												mBase = m.M
												v153 = m.ExcPending
												if v153 != 0 {
													v154 = int32(m.ExcTag)
													v155 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v11
													F___cxa_end_catch(m)
													mBase = m.M
													v159 = m.ExcPending
													if v159 != 0 {
														m.ExcPending = 0
														m.G0 = v11
														F__ZSt9terminatev(m)
														mBase = m.M
														v165 = m.ExcPending
														if v165 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														{
															m.ExcTag = uint32(v154)
															m.ExcVals[0] = uint64(v155)
															m.ExcPending = 1
														}
														return int32(0)
													}
												} else {
													F___cxa_end_catch(m)
													mBase = m.M
													v168 = m.ExcPending
													if v168 != 0 {
														return int32(0)
													} else {
														m.G0 = v11 + int32(16)
														return l0
													}
												}
											}
										} else {
											m.ExcPending = 1
											return int32(0)
										}
									} else {
										if v105 != 0 {
											v177 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v11+int32(4))
											mBase = m.M
											v178 = m.ExcPending
											if v178 != 0 {
												return int32(0)
											} else {
												m.G0 = v11 + int32(16)
												return l0
											}
										} else {
											v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107-int32(12))), 0, 4)))
											v111 = l0 + v110
											v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 16, 4)))
											F__ZNSt3__28ios_base5clearEj(m, v111, v112|int32(5))
											mBase = m.M
											v116 = m.ExcPending
											if v116 != 0 {
												v122 = int32(m.ExcTag)
												v123 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v11
												v128 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v11+int32(4))
												mBase = m.M
												v129 = m.ExcPending
												if v129 != 0 {
												} else {
													{
														m.ExcTag = uint32(v122)
														m.ExcVals[0] = uint64(v123)
														m.ExcPending = 1
													}
												}
												v136 = int32(m.ExcTag)
												v137 = int64(m.ExcVals[0])
												m.ExcPending = 0
												if v136 == int32(1) {
													m.G0 = v11
													v143 = F___cxa_begin_catch(m, int32(v137))
													mBase = m.M
													v146 = m.ExcPending
													if v146 != 0 {
														return int32(0)
													} else {
														v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147-int32(12))), 0, 4)))
														F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v150)
														mBase = m.M
														v153 = m.ExcPending
														if v153 != 0 {
															v154 = int32(m.ExcTag)
															v155 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v11
															F___cxa_end_catch(m)
															mBase = m.M
															v159 = m.ExcPending
															if v159 != 0 {
																m.ExcPending = 0
																m.G0 = v11
																F__ZSt9terminatev(m)
																mBase = m.M
																v165 = m.ExcPending
																if v165 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																{
																	m.ExcTag = uint32(v154)
																	m.ExcVals[0] = uint64(v155)
																	m.ExcPending = 1
																}
																return int32(0)
															}
														} else {
															F___cxa_end_catch(m)
															mBase = m.M
															v168 = m.ExcPending
															if v168 != 0 {
																return int32(0)
															} else {
																m.G0 = v11 + int32(16)
																return l0
															}
														}
													}
												} else {
													m.ExcPending = 1
													return int32(0)
												}
											} else {
												v177 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v11+int32(4))
												mBase = m.M
												v178 = m.ExcPending
												if v178 != 0 {
													return int32(0)
												} else {
													m.G0 = v11 + int32(16)
													return l0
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
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IPKvEERS3_T_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int64
	_ = v74
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v110 int64
	_ = v110
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v123 int64
	_ = v123
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int64
	_ = v141
	var v145 int32
	_ = v145
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v14 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryC1ERS3_(m, v10+int32(4), l0)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		v122 = int32(m.ExcTag)
		v123 = int64(m.ExcVals[0])
		m.ExcPending = 0
		if v122 == int32(1) {
			m.G0 = v10
			v129 = F___cxa_begin_catch(m, int32(v123))
			mBase = m.M
			v132 = m.ExcPending
			if v132 != 0 {
				return int32(0)
			} else {
				v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133-int32(12))), 0, 4)))
				F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v136)
				mBase = m.M
				v139 = m.ExcPending
				if v139 != 0 {
					v140 = int32(m.ExcTag)
					v141 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					F___cxa_end_catch(m)
					mBase = m.M
					v145 = m.ExcPending
					if v145 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v151 = m.ExcPending
						if v151 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v140)
							m.ExcVals[0] = uint64(v141)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					F___cxa_end_catch(m)
					mBase = m.M
					v154 = m.ExcPending
					if v154 != 0 {
						return int32(0)
					} else {
						m.G0 = v10 + int32(16)
						return l0
					}
				}
			}
		} else {
			m.ExcPending = 1
			return int32(0)
		}
	} else {
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 1))))
		if v16 != int32(1) {
			v162 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
			mBase = m.M
			v163 = m.ExcPending
			if v163 != 0 {
				return int32(0)
			} else {
				m.G0 = v10 + int32(16)
				return l0
			}
		} else {
			v19 = int32(12)
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21-v19)), 0, 4)))
			v28 = F__ZNSt3__26localeC1ERKS0_(m, v10+v19, l0+v24+int32(28))
			mBase = m.M
			v32 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v10+int32(12), int32(27464392))
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				v34 = int32(m.ExcTag)
				v35 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v40 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
				} else {
					{
						m.ExcTag = uint32(v34)
						m.ExcVals[0] = uint64(v35)
						m.ExcPending = 1
					}
				}
				v109 = int32(m.ExcTag)
				v110 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v115 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
				mBase = m.M
				v116 = m.ExcPending
				if v116 != 0 {
				} else {
					{
						m.ExcTag = uint32(v109)
						m.ExcVals[0] = uint64(v110)
						m.ExcPending = 1
					}
				}
				v122 = int32(m.ExcTag)
				v123 = int64(m.ExcVals[0])
				m.ExcPending = 0
				if v122 == int32(1) {
					m.G0 = v10
					v129 = F___cxa_begin_catch(m, int32(v123))
					mBase = m.M
					v132 = m.ExcPending
					if v132 != 0 {
						return int32(0)
					} else {
						v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133-int32(12))), 0, 4)))
						F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v136)
						mBase = m.M
						v139 = m.ExcPending
						if v139 != 0 {
							v140 = int32(m.ExcTag)
							v141 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							F___cxa_end_catch(m)
							mBase = m.M
							v145 = m.ExcPending
							if v145 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v151 = m.ExcPending
								if v151 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v140)
									m.ExcVals[0] = uint64(v141)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							F___cxa_end_catch(m)
							mBase = m.M
							v154 = m.ExcPending
							if v154 != 0 {
								return int32(0)
							} else {
								m.G0 = v10 + int32(16)
								return l0
							}
						}
					}
				} else {
					m.ExcPending = 1
					return int32(0)
				}
			} else {
				v45 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
				mBase = m.M
				v46 = m.ExcPending
				if v46 != 0 {
					v109 = int32(m.ExcTag)
					v110 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v115 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
					mBase = m.M
					v116 = m.ExcPending
					if v116 != 0 {
					} else {
						{
							m.ExcTag = uint32(v109)
							m.ExcVals[0] = uint64(v110)
							m.ExcPending = 1
						}
					}
					v122 = int32(m.ExcTag)
					v123 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v122 == int32(1) {
						m.G0 = v10
						v129 = F___cxa_begin_catch(m, int32(v123))
						mBase = m.M
						v132 = m.ExcPending
						if v132 != 0 {
							return int32(0)
						} else {
							v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133-int32(12))), 0, 4)))
							F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v136)
							mBase = m.M
							v139 = m.ExcPending
							if v139 != 0 {
								v140 = int32(m.ExcTag)
								v141 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								F___cxa_end_catch(m)
								mBase = m.M
								v145 = m.ExcPending
								if v145 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v151 = m.ExcPending
									if v151 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v140)
										m.ExcVals[0] = uint64(v141)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v154 = m.ExcPending
								if v154 != 0 {
									return int32(0)
								} else {
									m.G0 = v10 + int32(16)
									return l0
								}
							}
						}
					} else {
						m.ExcPending = 1
						return int32(0)
					}
				} else {
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47-int32(12))), 0, 4)))
					v51 = l0 + v50
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 24, 4)))
					v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 80, 1))))
					if v53 == int32(1) {
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 76, 4)))
						v89 = v56
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 40, 4)))
						v93 = m.T0[v92].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v32, v52, v51, base.I32_extend8_s(v89), l1)
						mBase = m.M
						v94 = m.ExcPending
						if v94 != 0 {
							v109 = int32(m.ExcTag)
							v110 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v115 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
							mBase = m.M
							v116 = m.ExcPending
							if v116 != 0 {
							} else {
								{
									m.ExcTag = uint32(v109)
									m.ExcVals[0] = uint64(v110)
									m.ExcPending = 1
								}
							}
							v122 = int32(m.ExcTag)
							v123 = int64(m.ExcVals[0])
							m.ExcPending = 0
							if v122 == int32(1) {
								m.G0 = v10
								v129 = F___cxa_begin_catch(m, int32(v123))
								mBase = m.M
								v132 = m.ExcPending
								if v132 != 0 {
									return int32(0)
								} else {
									v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133-int32(12))), 0, 4)))
									F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v136)
									mBase = m.M
									v139 = m.ExcPending
									if v139 != 0 {
										v140 = int32(m.ExcTag)
										v141 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										F___cxa_end_catch(m)
										mBase = m.M
										v145 = m.ExcPending
										if v145 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v151 = m.ExcPending
											if v151 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v140)
												m.ExcVals[0] = uint64(v141)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										F___cxa_end_catch(m)
										mBase = m.M
										v154 = m.ExcPending
										if v154 != 0 {
											return int32(0)
										} else {
											m.G0 = v10 + int32(16)
											return l0
										}
									}
								}
							} else {
								m.ExcPending = 1
								return int32(0)
							}
						} else {
							if v93 != 0 {
								v162 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
								mBase = m.M
								v163 = m.ExcPending
								if v163 != 0 {
									return int32(0)
								} else {
									m.G0 = v10 + int32(16)
									return l0
								}
							} else {
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95-int32(12))), 0, 4)))
								v99 = l0 + v98
								v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 16, 4)))
								F__ZNSt3__28ios_base5clearEj(m, v99, v100|int32(5))
								mBase = m.M
								v104 = m.ExcPending
								if v104 != 0 {
									v109 = int32(m.ExcTag)
									v110 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v115 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
									mBase = m.M
									v116 = m.ExcPending
									if v116 != 0 {
									} else {
										{
											m.ExcTag = uint32(v109)
											m.ExcVals[0] = uint64(v110)
											m.ExcPending = 1
										}
									}
									v122 = int32(m.ExcTag)
									v123 = int64(m.ExcVals[0])
									m.ExcPending = 0
									if v122 == int32(1) {
										m.G0 = v10
										v129 = F___cxa_begin_catch(m, int32(v123))
										mBase = m.M
										v132 = m.ExcPending
										if v132 != 0 {
											return int32(0)
										} else {
											v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133-int32(12))), 0, 4)))
											F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v136)
											mBase = m.M
											v139 = m.ExcPending
											if v139 != 0 {
												v140 = int32(m.ExcTag)
												v141 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												F___cxa_end_catch(m)
												mBase = m.M
												v145 = m.ExcPending
												if v145 != 0 {
													m.ExcPending = 0
													m.G0 = v10
													F__ZSt9terminatev(m)
													mBase = m.M
													v151 = m.ExcPending
													if v151 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v140)
														m.ExcVals[0] = uint64(v141)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												F___cxa_end_catch(m)
												mBase = m.M
												v154 = m.ExcPending
												if v154 != 0 {
													return int32(0)
												} else {
													m.G0 = v10 + int32(16)
													return l0
												}
											}
										}
									} else {
										m.ExcPending = 1
										return int32(0)
									}
								} else {
									v162 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
									mBase = m.M
									v163 = m.ExcPending
									if v163 != 0 {
										return int32(0)
									} else {
										m.G0 = v10 + int32(16)
										return l0
									}
								}
							}
						}
					} else {
						v61 = F__ZNSt3__26localeC1ERKS0_(m, v10+int32(12), v51+int32(28))
						mBase = m.M
						v65 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v10+int32(12), int32(27464712))
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
							v73 = int32(m.ExcTag)
							v74 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v79 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
							mBase = m.M
							v80 = m.ExcPending
							if v80 != 0 {
							} else {
								{
									m.ExcTag = uint32(v73)
									m.ExcVals[0] = uint64(v74)
									m.ExcPending = 1
								}
							}
							v109 = int32(m.ExcTag)
							v110 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v115 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
							mBase = m.M
							v116 = m.ExcPending
							if v116 != 0 {
							} else {
								{
									m.ExcTag = uint32(v109)
									m.ExcVals[0] = uint64(v110)
									m.ExcPending = 1
								}
							}
							v122 = int32(m.ExcTag)
							v123 = int64(m.ExcVals[0])
							m.ExcPending = 0
							if v122 == int32(1) {
								m.G0 = v10
								v129 = F___cxa_begin_catch(m, int32(v123))
								mBase = m.M
								v132 = m.ExcPending
								if v132 != 0 {
									return int32(0)
								} else {
									v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133-int32(12))), 0, 4)))
									F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v136)
									mBase = m.M
									v139 = m.ExcPending
									if v139 != 0 {
										v140 = int32(m.ExcTag)
										v141 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										F___cxa_end_catch(m)
										mBase = m.M
										v145 = m.ExcPending
										if v145 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v151 = m.ExcPending
											if v151 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v140)
												m.ExcVals[0] = uint64(v141)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										F___cxa_end_catch(m)
										mBase = m.M
										v154 = m.ExcPending
										if v154 != 0 {
											return int32(0)
										} else {
											m.G0 = v10 + int32(16)
											return l0
										}
									}
								}
							} else {
								m.ExcPending = 1
								return int32(0)
							}
						} else {
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 28, 4)))
							v70 = m.T0[v69].(func(*base.Module, int32, int32) int32)(m, v65, int32(32))
							mBase = m.M
							v71 = m.ExcPending
							if v71 != 0 {
								v73 = int32(m.ExcTag)
								v74 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v79 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
								mBase = m.M
								v80 = m.ExcPending
								if v80 != 0 {
								} else {
									{
										m.ExcTag = uint32(v73)
										m.ExcVals[0] = uint64(v74)
										m.ExcPending = 1
									}
								}
								v109 = int32(m.ExcTag)
								v110 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v115 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
								mBase = m.M
								v116 = m.ExcPending
								if v116 != 0 {
								} else {
									{
										m.ExcTag = uint32(v109)
										m.ExcVals[0] = uint64(v110)
										m.ExcPending = 1
									}
								}
								v122 = int32(m.ExcTag)
								v123 = int64(m.ExcVals[0])
								m.ExcPending = 0
								if v122 == int32(1) {
									m.G0 = v10
									v129 = F___cxa_begin_catch(m, int32(v123))
									mBase = m.M
									v132 = m.ExcPending
									if v132 != 0 {
										return int32(0)
									} else {
										v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133-int32(12))), 0, 4)))
										F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v136)
										mBase = m.M
										v139 = m.ExcPending
										if v139 != 0 {
											v140 = int32(m.ExcTag)
											v141 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											F___cxa_end_catch(m)
											mBase = m.M
											v145 = m.ExcPending
											if v145 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v151 = m.ExcPending
												if v151 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v140)
													m.ExcVals[0] = uint64(v141)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											F___cxa_end_catch(m)
											mBase = m.M
											v154 = m.ExcPending
											if v154 != 0 {
												return int32(0)
											} else {
												m.G0 = v10 + int32(16)
												return l0
											}
										}
									}
								} else {
									m.ExcPending = 1
									return int32(0)
								}
							} else {
								v84 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
								mBase = m.M
								v85 = m.ExcPending
								if v85 != 0 {
									v109 = int32(m.ExcTag)
									v110 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v115 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
									mBase = m.M
									v116 = m.ExcPending
									if v116 != 0 {
									} else {
										{
											m.ExcTag = uint32(v109)
											m.ExcVals[0] = uint64(v110)
											m.ExcPending = 1
										}
									}
									v122 = int32(m.ExcTag)
									v123 = int64(m.ExcVals[0])
									m.ExcPending = 0
									if v122 == int32(1) {
										m.G0 = v10
										v129 = F___cxa_begin_catch(m, int32(v123))
										mBase = m.M
										v132 = m.ExcPending
										if v132 != 0 {
											return int32(0)
										} else {
											v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133-int32(12))), 0, 4)))
											F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v136)
											mBase = m.M
											v139 = m.ExcPending
											if v139 != 0 {
												v140 = int32(m.ExcTag)
												v141 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												F___cxa_end_catch(m)
												mBase = m.M
												v145 = m.ExcPending
												if v145 != 0 {
													m.ExcPending = 0
													m.G0 = v10
													F__ZSt9terminatev(m)
													mBase = m.M
													v151 = m.ExcPending
													if v151 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v140)
														m.ExcVals[0] = uint64(v141)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												F___cxa_end_catch(m)
												mBase = m.M
												v154 = m.ExcPending
												if v154 != 0 {
													return int32(0)
												} else {
													m.G0 = v10 + int32(16)
													return l0
												}
											}
										}
									} else {
										m.ExcPending = 1
										return int32(0)
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 76, 4))) = v70
									v87 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 80, 1))) = uint8(v87)
									v89 = v70
									v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
									v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 40, 4)))
									v93 = m.T0[v92].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v32, v52, v51, base.I32_extend8_s(v89), l1)
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										v109 = int32(m.ExcTag)
										v110 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v115 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
										mBase = m.M
										v116 = m.ExcPending
										if v116 != 0 {
										} else {
											{
												m.ExcTag = uint32(v109)
												m.ExcVals[0] = uint64(v110)
												m.ExcPending = 1
											}
										}
										v122 = int32(m.ExcTag)
										v123 = int64(m.ExcVals[0])
										m.ExcPending = 0
										if v122 == int32(1) {
											m.G0 = v10
											v129 = F___cxa_begin_catch(m, int32(v123))
											mBase = m.M
											v132 = m.ExcPending
											if v132 != 0 {
												return int32(0)
											} else {
												v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133-int32(12))), 0, 4)))
												F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v136)
												mBase = m.M
												v139 = m.ExcPending
												if v139 != 0 {
													v140 = int32(m.ExcTag)
													v141 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													F___cxa_end_catch(m)
													mBase = m.M
													v145 = m.ExcPending
													if v145 != 0 {
														m.ExcPending = 0
														m.G0 = v10
														F__ZSt9terminatev(m)
														mBase = m.M
														v151 = m.ExcPending
														if v151 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														{
															m.ExcTag = uint32(v140)
															m.ExcVals[0] = uint64(v141)
															m.ExcPending = 1
														}
														return int32(0)
													}
												} else {
													F___cxa_end_catch(m)
													mBase = m.M
													v154 = m.ExcPending
													if v154 != 0 {
														return int32(0)
													} else {
														m.G0 = v10 + int32(16)
														return l0
													}
												}
											}
										} else {
											m.ExcPending = 1
											return int32(0)
										}
									} else {
										if v93 != 0 {
											v162 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
											mBase = m.M
											v163 = m.ExcPending
											if v163 != 0 {
												return int32(0)
											} else {
												m.G0 = v10 + int32(16)
												return l0
											}
										} else {
											v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95-int32(12))), 0, 4)))
											v99 = l0 + v98
											v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 16, 4)))
											F__ZNSt3__28ios_base5clearEj(m, v99, v100|int32(5))
											mBase = m.M
											v104 = m.ExcPending
											if v104 != 0 {
												v109 = int32(m.ExcTag)
												v110 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v115 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
												mBase = m.M
												v116 = m.ExcPending
												if v116 != 0 {
												} else {
													{
														m.ExcTag = uint32(v109)
														m.ExcVals[0] = uint64(v110)
														m.ExcPending = 1
													}
												}
												v122 = int32(m.ExcTag)
												v123 = int64(m.ExcVals[0])
												m.ExcPending = 0
												if v122 == int32(1) {
													m.G0 = v10
													v129 = F___cxa_begin_catch(m, int32(v123))
													mBase = m.M
													v132 = m.ExcPending
													if v132 != 0 {
														return int32(0)
													} else {
														v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133-int32(12))), 0, 4)))
														F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v136)
														mBase = m.M
														v139 = m.ExcPending
														if v139 != 0 {
															v140 = int32(m.ExcTag)
															v141 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v10
															F___cxa_end_catch(m)
															mBase = m.M
															v145 = m.ExcPending
															if v145 != 0 {
																m.ExcPending = 0
																m.G0 = v10
																F__ZSt9terminatev(m)
																mBase = m.M
																v151 = m.ExcPending
																if v151 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																{
																	m.ExcTag = uint32(v140)
																	m.ExcVals[0] = uint64(v141)
																	m.ExcPending = 1
																}
																return int32(0)
															}
														} else {
															F___cxa_end_catch(m)
															mBase = m.M
															v154 = m.ExcPending
															if v154 != 0 {
																return int32(0)
															} else {
																m.G0 = v10 + int32(16)
																return l0
															}
														}
													}
												} else {
													m.ExcPending = 1
													return int32(0)
												}
											} else {
												v162 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
												mBase = m.M
												v163 = m.ExcPending
												if v163 != 0 {
													return int32(0)
												} else {
													m.G0 = v10 + int32(16)
													return l0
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
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEED1Ev(m *base.Module, l0 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F__ZNSt3__28ios_baseD2Ev(m, l0+int32(4))
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return l0
	}
}
func F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE3putEw(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int64
	_ = v65
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int64
	_ = v83
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v12 = F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE6sentryC1ERS3_(m, v8+int32(8), l0)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		v64 = int32(m.ExcTag)
		v65 = int64(m.ExcVals[0])
		m.ExcPending = 0
		if v64 == int32(1) {
			m.G0 = v8
			v71 = F___cxa_begin_catch(m, int32(v65))
			mBase = m.M
			v74 = m.ExcPending
			if v74 != 0 {
				return int32(0)
			} else {
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75-int32(12))), 0, 4)))
				F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v78)
				mBase = m.M
				v81 = m.ExcPending
				if v81 != 0 {
					v82 = int32(m.ExcTag)
					v83 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					F___cxa_end_catch(m)
					mBase = m.M
					v87 = m.ExcPending
					if v87 != 0 {
						m.ExcPending = 0
						m.G0 = v8
						F__ZSt9terminatev(m)
						mBase = m.M
						v93 = m.ExcPending
						if v93 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v82)
							m.ExcVals[0] = uint64(v83)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					F___cxa_end_catch(m)
					mBase = m.M
					v96 = m.ExcPending
					if v96 != 0 {
						return int32(0)
					} else {
						m.G0 = v8 + int32(16)
						return l0
					}
				}
			}
		} else {
			m.ExcPending = 1
			return int32(0)
		}
	} else {
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 1))))
		if v14 != int32(1) {
			v103 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v8+int32(8))
			mBase = m.M
			v104 = m.ExcPending
			if v104 != 0 {
				return int32(0)
			} else {
				m.G0 = v8 + int32(16)
				return l0
			}
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17-int32(12))), 0, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v20)), 24, 4)))
			if v22 != 0 {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4)))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 28, 4)))
				if v23 == v24 {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 52, 4)))
					v28 = m.T0[v27].(func(*base.Module, int32, int32) int32)(m, v22, l1)
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						v52 = int32(m.ExcTag)
						v53 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						v58 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v8+int32(8))
						mBase = m.M
						v59 = m.ExcPending
						if v59 != 0 {
						} else {
							{
								m.ExcTag = uint32(v52)
								m.ExcVals[0] = uint64(v53)
								m.ExcPending = 1
							}
						}
						v64 = int32(m.ExcTag)
						v65 = int64(m.ExcVals[0])
						m.ExcPending = 0
						if v64 == int32(1) {
							m.G0 = v8
							v71 = F___cxa_begin_catch(m, int32(v65))
							mBase = m.M
							v74 = m.ExcPending
							if v74 != 0 {
								return int32(0)
							} else {
								v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75-int32(12))), 0, 4)))
								F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v78)
								mBase = m.M
								v81 = m.ExcPending
								if v81 != 0 {
									v82 = int32(m.ExcTag)
									v83 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									F___cxa_end_catch(m)
									mBase = m.M
									v87 = m.ExcPending
									if v87 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v93 = m.ExcPending
										if v93 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v82)
											m.ExcVals[0] = uint64(v83)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									F___cxa_end_catch(m)
									mBase = m.M
									v96 = m.ExcPending
									if v96 != 0 {
										return int32(0)
									} else {
										m.G0 = v8 + int32(16)
										return l0
									}
								}
							}
						} else {
							m.ExcPending = 1
							return int32(0)
						}
					} else {
						v34 = v28
						if v34 != int32(-1) {
							v103 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v8+int32(8))
							mBase = m.M
							v104 = m.ExcPending
							if v104 != 0 {
								return int32(0)
							} else {
								m.G0 = v8 + int32(16)
								return l0
							}
						} else {
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37-int32(12))), 0, 4)))
							v43 = v40
							v44 = v43 + l0
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4)))
							F__ZNSt3__28ios_base5clearEj(m, v44, v45|int32(1))
							mBase = m.M
							v49 = m.ExcPending
							if v49 != 0 {
								v52 = int32(m.ExcTag)
								v53 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								v58 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v8+int32(8))
								mBase = m.M
								v59 = m.ExcPending
								if v59 != 0 {
								} else {
									{
										m.ExcTag = uint32(v52)
										m.ExcVals[0] = uint64(v53)
										m.ExcPending = 1
									}
								}
								v64 = int32(m.ExcTag)
								v65 = int64(m.ExcVals[0])
								m.ExcPending = 0
								if v64 == int32(1) {
									m.G0 = v8
									v71 = F___cxa_begin_catch(m, int32(v65))
									mBase = m.M
									v74 = m.ExcPending
									if v74 != 0 {
										return int32(0)
									} else {
										v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75-int32(12))), 0, 4)))
										F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v78)
										mBase = m.M
										v81 = m.ExcPending
										if v81 != 0 {
											v82 = int32(m.ExcTag)
											v83 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v8
											F___cxa_end_catch(m)
											mBase = m.M
											v87 = m.ExcPending
											if v87 != 0 {
												m.ExcPending = 0
												m.G0 = v8
												F__ZSt9terminatev(m)
												mBase = m.M
												v93 = m.ExcPending
												if v93 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v82)
													m.ExcVals[0] = uint64(v83)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											F___cxa_end_catch(m)
											mBase = m.M
											v96 = m.ExcPending
											if v96 != 0 {
												return int32(0)
											} else {
												m.G0 = v8 + int32(16)
												return l0
											}
										}
									}
								} else {
									m.ExcPending = 1
									return int32(0)
								}
							} else {
								v103 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v8+int32(8))
								mBase = m.M
								v104 = m.ExcPending
								if v104 != 0 {
									return int32(0)
								} else {
									m.G0 = v8 + int32(16)
									return l0
								}
							}
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = l1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = v23 + int32(4)
					v34 = l1
					if v34 != int32(-1) {
						v103 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v8+int32(8))
						mBase = m.M
						v104 = m.ExcPending
						if v104 != 0 {
							return int32(0)
						} else {
							m.G0 = v8 + int32(16)
							return l0
						}
					} else {
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37-int32(12))), 0, 4)))
						v43 = v40
						v44 = v43 + l0
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4)))
						F__ZNSt3__28ios_base5clearEj(m, v44, v45|int32(1))
						mBase = m.M
						v49 = m.ExcPending
						if v49 != 0 {
							v52 = int32(m.ExcTag)
							v53 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v8
							v58 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v8+int32(8))
							mBase = m.M
							v59 = m.ExcPending
							if v59 != 0 {
							} else {
								{
									m.ExcTag = uint32(v52)
									m.ExcVals[0] = uint64(v53)
									m.ExcPending = 1
								}
							}
							v64 = int32(m.ExcTag)
							v65 = int64(m.ExcVals[0])
							m.ExcPending = 0
							if v64 == int32(1) {
								m.G0 = v8
								v71 = F___cxa_begin_catch(m, int32(v65))
								mBase = m.M
								v74 = m.ExcPending
								if v74 != 0 {
									return int32(0)
								} else {
									v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75-int32(12))), 0, 4)))
									F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v78)
									mBase = m.M
									v81 = m.ExcPending
									if v81 != 0 {
										v82 = int32(m.ExcTag)
										v83 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v8
										F___cxa_end_catch(m)
										mBase = m.M
										v87 = m.ExcPending
										if v87 != 0 {
											m.ExcPending = 0
											m.G0 = v8
											F__ZSt9terminatev(m)
											mBase = m.M
											v93 = m.ExcPending
											if v93 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v82)
												m.ExcVals[0] = uint64(v83)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										F___cxa_end_catch(m)
										mBase = m.M
										v96 = m.ExcPending
										if v96 != 0 {
											return int32(0)
										} else {
											m.G0 = v8 + int32(16)
											return l0
										}
									}
								}
							} else {
								m.ExcPending = 1
								return int32(0)
							}
						} else {
							v103 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v8+int32(8))
							mBase = m.M
							v104 = m.ExcPending
							if v104 != 0 {
								return int32(0)
							} else {
								m.G0 = v8 + int32(16)
								return l0
							}
						}
					}
				}
			} else {
				v43 = v20
				v44 = v43 + l0
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4)))
				F__ZNSt3__28ios_base5clearEj(m, v44, v45|int32(1))
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					v52 = int32(m.ExcTag)
					v53 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v58 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v8+int32(8))
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
					} else {
						{
							m.ExcTag = uint32(v52)
							m.ExcVals[0] = uint64(v53)
							m.ExcPending = 1
						}
					}
					v64 = int32(m.ExcTag)
					v65 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v64 == int32(1) {
						m.G0 = v8
						v71 = F___cxa_begin_catch(m, int32(v65))
						mBase = m.M
						v74 = m.ExcPending
						if v74 != 0 {
							return int32(0)
						} else {
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75-int32(12))), 0, 4)))
							F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v78)
							mBase = m.M
							v81 = m.ExcPending
							if v81 != 0 {
								v82 = int32(m.ExcTag)
								v83 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								F___cxa_end_catch(m)
								mBase = m.M
								v87 = m.ExcPending
								if v87 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v93 = m.ExcPending
									if v93 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v82)
										m.ExcVals[0] = uint64(v83)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v96 = m.ExcPending
								if v96 != 0 {
									return int32(0)
								} else {
									m.G0 = v8 + int32(16)
									return l0
								}
							}
						}
					} else {
						m.ExcPending = 1
						return int32(0)
					}
				} else {
					v103 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v8+int32(8))
					mBase = m.M
					v104 = m.ExcPending
					if v104 != 0 {
						return int32(0)
					} else {
						m.G0 = v8 + int32(16)
						return l0
					}
				}
			}
		}
	}
}
func F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE9__put_numB8ne200100IyEERS3_T_(m *base.Module, l0 int32, l1 int64) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int64
	_ = v74
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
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
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v109 int64
	_ = v109
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v122 int64
	_ = v122
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int64
	_ = v140
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v14 = F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE6sentryC1ERS3_(m, v10+int32(4), l0)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		v121 = int32(m.ExcTag)
		v122 = int64(m.ExcVals[0])
		m.ExcPending = 0
		if v121 == int32(1) {
			m.G0 = v10
			v128 = F___cxa_begin_catch(m, int32(v122))
			mBase = m.M
			v131 = m.ExcPending
			if v131 != 0 {
				return int32(0)
			} else {
				v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
				F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
				mBase = m.M
				v138 = m.ExcPending
				if v138 != 0 {
					v139 = int32(m.ExcTag)
					v140 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					F___cxa_end_catch(m)
					mBase = m.M
					v144 = m.ExcPending
					if v144 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v150 = m.ExcPending
						if v150 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v139)
							m.ExcVals[0] = uint64(v140)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					F___cxa_end_catch(m)
					mBase = m.M
					v153 = m.ExcPending
					if v153 != 0 {
						return int32(0)
					} else {
						m.G0 = v10 + int32(16)
						return l0
					}
				}
			}
		} else {
			m.ExcPending = 1
			return int32(0)
		}
	} else {
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 1))))
		if v16 != int32(1) {
			v161 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
			mBase = m.M
			v162 = m.ExcPending
			if v162 != 0 {
				return int32(0)
			} else {
				m.G0 = v10 + int32(16)
				return l0
			}
		} else {
			v19 = int32(12)
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21-v19)), 0, 4)))
			v28 = F__ZNSt3__26localeC1ERKS0_(m, v10+v19, l0+v24+int32(28))
			mBase = m.M
			v32 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v10+int32(12), int32(27464400))
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				v34 = int32(m.ExcTag)
				v35 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v40 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
				} else {
					{
						m.ExcTag = uint32(v34)
						m.ExcVals[0] = uint64(v35)
						m.ExcPending = 1
					}
				}
				v108 = int32(m.ExcTag)
				v109 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v114 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
				mBase = m.M
				v115 = m.ExcPending
				if v115 != 0 {
				} else {
					{
						m.ExcTag = uint32(v108)
						m.ExcVals[0] = uint64(v109)
						m.ExcPending = 1
					}
				}
				v121 = int32(m.ExcTag)
				v122 = int64(m.ExcVals[0])
				m.ExcPending = 0
				if v121 == int32(1) {
					m.G0 = v10
					v128 = F___cxa_begin_catch(m, int32(v122))
					mBase = m.M
					v131 = m.ExcPending
					if v131 != 0 {
						return int32(0)
					} else {
						v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
						F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
						mBase = m.M
						v138 = m.ExcPending
						if v138 != 0 {
							v139 = int32(m.ExcTag)
							v140 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							F___cxa_end_catch(m)
							mBase = m.M
							v144 = m.ExcPending
							if v144 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v150 = m.ExcPending
								if v150 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v139)
									m.ExcVals[0] = uint64(v140)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							F___cxa_end_catch(m)
							mBase = m.M
							v153 = m.ExcPending
							if v153 != 0 {
								return int32(0)
							} else {
								m.G0 = v10 + int32(16)
								return l0
							}
						}
					}
				} else {
					m.ExcPending = 1
					return int32(0)
				}
			} else {
				v45 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
				mBase = m.M
				v46 = m.ExcPending
				if v46 != 0 {
					v108 = int32(m.ExcTag)
					v109 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v114 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
					mBase = m.M
					v115 = m.ExcPending
					if v115 != 0 {
					} else {
						{
							m.ExcTag = uint32(v108)
							m.ExcVals[0] = uint64(v109)
							m.ExcPending = 1
						}
					}
					v121 = int32(m.ExcTag)
					v122 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v121 == int32(1) {
						m.G0 = v10
						v128 = F___cxa_begin_catch(m, int32(v122))
						mBase = m.M
						v131 = m.ExcPending
						if v131 != 0 {
							return int32(0)
						} else {
							v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
							F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
							mBase = m.M
							v138 = m.ExcPending
							if v138 != 0 {
								v139 = int32(m.ExcTag)
								v140 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								F___cxa_end_catch(m)
								mBase = m.M
								v144 = m.ExcPending
								if v144 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v150 = m.ExcPending
									if v150 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v139)
										m.ExcVals[0] = uint64(v140)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v153 = m.ExcPending
								if v153 != 0 {
									return int32(0)
								} else {
									m.G0 = v10 + int32(16)
									return l0
								}
							}
						}
					} else {
						m.ExcPending = 1
						return int32(0)
					}
				} else {
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47-int32(12))), 0, 4)))
					v51 = l0 + v50
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 24, 4)))
					v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 80, 1))))
					if v53 == int32(1) {
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 76, 4)))
						v89 = v56
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 28, 4)))
						v92 = m.T0[v91].(func(*base.Module, int32, int32, int32, int32, int64) int32)(m, v32, v52, v51, v89, l1)
						mBase = m.M
						v93 = m.ExcPending
						if v93 != 0 {
							v108 = int32(m.ExcTag)
							v109 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v114 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
							mBase = m.M
							v115 = m.ExcPending
							if v115 != 0 {
							} else {
								{
									m.ExcTag = uint32(v108)
									m.ExcVals[0] = uint64(v109)
									m.ExcPending = 1
								}
							}
							v121 = int32(m.ExcTag)
							v122 = int64(m.ExcVals[0])
							m.ExcPending = 0
							if v121 == int32(1) {
								m.G0 = v10
								v128 = F___cxa_begin_catch(m, int32(v122))
								mBase = m.M
								v131 = m.ExcPending
								if v131 != 0 {
									return int32(0)
								} else {
									v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
									F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
									mBase = m.M
									v138 = m.ExcPending
									if v138 != 0 {
										v139 = int32(m.ExcTag)
										v140 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										F___cxa_end_catch(m)
										mBase = m.M
										v144 = m.ExcPending
										if v144 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v150 = m.ExcPending
											if v150 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v139)
												m.ExcVals[0] = uint64(v140)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										F___cxa_end_catch(m)
										mBase = m.M
										v153 = m.ExcPending
										if v153 != 0 {
											return int32(0)
										} else {
											m.G0 = v10 + int32(16)
											return l0
										}
									}
								}
							} else {
								m.ExcPending = 1
								return int32(0)
							}
						} else {
							if v92 != 0 {
								v161 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
								mBase = m.M
								v162 = m.ExcPending
								if v162 != 0 {
									return int32(0)
								} else {
									m.G0 = v10 + int32(16)
									return l0
								}
							} else {
								v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94-int32(12))), 0, 4)))
								v98 = l0 + v97
								v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 16, 4)))
								F__ZNSt3__28ios_base5clearEj(m, v98, v99|int32(5))
								mBase = m.M
								v103 = m.ExcPending
								if v103 != 0 {
									v108 = int32(m.ExcTag)
									v109 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v114 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
									mBase = m.M
									v115 = m.ExcPending
									if v115 != 0 {
									} else {
										{
											m.ExcTag = uint32(v108)
											m.ExcVals[0] = uint64(v109)
											m.ExcPending = 1
										}
									}
									v121 = int32(m.ExcTag)
									v122 = int64(m.ExcVals[0])
									m.ExcPending = 0
									if v121 == int32(1) {
										m.G0 = v10
										v128 = F___cxa_begin_catch(m, int32(v122))
										mBase = m.M
										v131 = m.ExcPending
										if v131 != 0 {
											return int32(0)
										} else {
											v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
											F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
											mBase = m.M
											v138 = m.ExcPending
											if v138 != 0 {
												v139 = int32(m.ExcTag)
												v140 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												F___cxa_end_catch(m)
												mBase = m.M
												v144 = m.ExcPending
												if v144 != 0 {
													m.ExcPending = 0
													m.G0 = v10
													F__ZSt9terminatev(m)
													mBase = m.M
													v150 = m.ExcPending
													if v150 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v139)
														m.ExcVals[0] = uint64(v140)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												F___cxa_end_catch(m)
												mBase = m.M
												v153 = m.ExcPending
												if v153 != 0 {
													return int32(0)
												} else {
													m.G0 = v10 + int32(16)
													return l0
												}
											}
										}
									} else {
										m.ExcPending = 1
										return int32(0)
									}
								} else {
									v161 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
									mBase = m.M
									v162 = m.ExcPending
									if v162 != 0 {
										return int32(0)
									} else {
										m.G0 = v10 + int32(16)
										return l0
									}
								}
							}
						}
					} else {
						v61 = F__ZNSt3__26localeC1ERKS0_(m, v10+int32(12), v51+int32(28))
						mBase = m.M
						v65 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v10+int32(12), int32(27464704))
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
							v73 = int32(m.ExcTag)
							v74 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v79 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
							mBase = m.M
							v80 = m.ExcPending
							if v80 != 0 {
							} else {
								{
									m.ExcTag = uint32(v73)
									m.ExcVals[0] = uint64(v74)
									m.ExcPending = 1
								}
							}
							v108 = int32(m.ExcTag)
							v109 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v114 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
							mBase = m.M
							v115 = m.ExcPending
							if v115 != 0 {
							} else {
								{
									m.ExcTag = uint32(v108)
									m.ExcVals[0] = uint64(v109)
									m.ExcPending = 1
								}
							}
							v121 = int32(m.ExcTag)
							v122 = int64(m.ExcVals[0])
							m.ExcPending = 0
							if v121 == int32(1) {
								m.G0 = v10
								v128 = F___cxa_begin_catch(m, int32(v122))
								mBase = m.M
								v131 = m.ExcPending
								if v131 != 0 {
									return int32(0)
								} else {
									v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
									F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
									mBase = m.M
									v138 = m.ExcPending
									if v138 != 0 {
										v139 = int32(m.ExcTag)
										v140 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										F___cxa_end_catch(m)
										mBase = m.M
										v144 = m.ExcPending
										if v144 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v150 = m.ExcPending
											if v150 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v139)
												m.ExcVals[0] = uint64(v140)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										F___cxa_end_catch(m)
										mBase = m.M
										v153 = m.ExcPending
										if v153 != 0 {
											return int32(0)
										} else {
											m.G0 = v10 + int32(16)
											return l0
										}
									}
								}
							} else {
								m.ExcPending = 1
								return int32(0)
							}
						} else {
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 44, 4)))
							v70 = m.T0[v69].(func(*base.Module, int32, int32) int32)(m, v65, int32(32))
							mBase = m.M
							v71 = m.ExcPending
							if v71 != 0 {
								v73 = int32(m.ExcTag)
								v74 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v79 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
								mBase = m.M
								v80 = m.ExcPending
								if v80 != 0 {
								} else {
									{
										m.ExcTag = uint32(v73)
										m.ExcVals[0] = uint64(v74)
										m.ExcPending = 1
									}
								}
								v108 = int32(m.ExcTag)
								v109 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v114 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
								mBase = m.M
								v115 = m.ExcPending
								if v115 != 0 {
								} else {
									{
										m.ExcTag = uint32(v108)
										m.ExcVals[0] = uint64(v109)
										m.ExcPending = 1
									}
								}
								v121 = int32(m.ExcTag)
								v122 = int64(m.ExcVals[0])
								m.ExcPending = 0
								if v121 == int32(1) {
									m.G0 = v10
									v128 = F___cxa_begin_catch(m, int32(v122))
									mBase = m.M
									v131 = m.ExcPending
									if v131 != 0 {
										return int32(0)
									} else {
										v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
										F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
										mBase = m.M
										v138 = m.ExcPending
										if v138 != 0 {
											v139 = int32(m.ExcTag)
											v140 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											F___cxa_end_catch(m)
											mBase = m.M
											v144 = m.ExcPending
											if v144 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v150 = m.ExcPending
												if v150 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v139)
													m.ExcVals[0] = uint64(v140)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											F___cxa_end_catch(m)
											mBase = m.M
											v153 = m.ExcPending
											if v153 != 0 {
												return int32(0)
											} else {
												m.G0 = v10 + int32(16)
												return l0
											}
										}
									}
								} else {
									m.ExcPending = 1
									return int32(0)
								}
							} else {
								v84 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
								mBase = m.M
								v85 = m.ExcPending
								if v85 != 0 {
									v108 = int32(m.ExcTag)
									v109 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v114 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
									mBase = m.M
									v115 = m.ExcPending
									if v115 != 0 {
									} else {
										{
											m.ExcTag = uint32(v108)
											m.ExcVals[0] = uint64(v109)
											m.ExcPending = 1
										}
									}
									v121 = int32(m.ExcTag)
									v122 = int64(m.ExcVals[0])
									m.ExcPending = 0
									if v121 == int32(1) {
										m.G0 = v10
										v128 = F___cxa_begin_catch(m, int32(v122))
										mBase = m.M
										v131 = m.ExcPending
										if v131 != 0 {
											return int32(0)
										} else {
											v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
											F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
											mBase = m.M
											v138 = m.ExcPending
											if v138 != 0 {
												v139 = int32(m.ExcTag)
												v140 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												F___cxa_end_catch(m)
												mBase = m.M
												v144 = m.ExcPending
												if v144 != 0 {
													m.ExcPending = 0
													m.G0 = v10
													F__ZSt9terminatev(m)
													mBase = m.M
													v150 = m.ExcPending
													if v150 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v139)
														m.ExcVals[0] = uint64(v140)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												F___cxa_end_catch(m)
												mBase = m.M
												v153 = m.ExcPending
												if v153 != 0 {
													return int32(0)
												} else {
													m.G0 = v10 + int32(16)
													return l0
												}
											}
										}
									} else {
										m.ExcPending = 1
										return int32(0)
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 76, 4))) = v70
									v87 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 80, 1))) = uint8(v87)
									v89 = v70
									v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
									v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 28, 4)))
									v92 = m.T0[v91].(func(*base.Module, int32, int32, int32, int32, int64) int32)(m, v32, v52, v51, v89, l1)
									mBase = m.M
									v93 = m.ExcPending
									if v93 != 0 {
										v108 = int32(m.ExcTag)
										v109 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v114 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
										mBase = m.M
										v115 = m.ExcPending
										if v115 != 0 {
										} else {
											{
												m.ExcTag = uint32(v108)
												m.ExcVals[0] = uint64(v109)
												m.ExcPending = 1
											}
										}
										v121 = int32(m.ExcTag)
										v122 = int64(m.ExcVals[0])
										m.ExcPending = 0
										if v121 == int32(1) {
											m.G0 = v10
											v128 = F___cxa_begin_catch(m, int32(v122))
											mBase = m.M
											v131 = m.ExcPending
											if v131 != 0 {
												return int32(0)
											} else {
												v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
												F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
												mBase = m.M
												v138 = m.ExcPending
												if v138 != 0 {
													v139 = int32(m.ExcTag)
													v140 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													F___cxa_end_catch(m)
													mBase = m.M
													v144 = m.ExcPending
													if v144 != 0 {
														m.ExcPending = 0
														m.G0 = v10
														F__ZSt9terminatev(m)
														mBase = m.M
														v150 = m.ExcPending
														if v150 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														{
															m.ExcTag = uint32(v139)
															m.ExcVals[0] = uint64(v140)
															m.ExcPending = 1
														}
														return int32(0)
													}
												} else {
													F___cxa_end_catch(m)
													mBase = m.M
													v153 = m.ExcPending
													if v153 != 0 {
														return int32(0)
													} else {
														m.G0 = v10 + int32(16)
														return l0
													}
												}
											}
										} else {
											m.ExcPending = 1
											return int32(0)
										}
									} else {
										if v92 != 0 {
											v161 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
											mBase = m.M
											v162 = m.ExcPending
											if v162 != 0 {
												return int32(0)
											} else {
												m.G0 = v10 + int32(16)
												return l0
											}
										} else {
											v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94-int32(12))), 0, 4)))
											v98 = l0 + v97
											v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 16, 4)))
											F__ZNSt3__28ios_base5clearEj(m, v98, v99|int32(5))
											mBase = m.M
											v103 = m.ExcPending
											if v103 != 0 {
												v108 = int32(m.ExcTag)
												v109 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v114 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
												mBase = m.M
												v115 = m.ExcPending
												if v115 != 0 {
												} else {
													{
														m.ExcTag = uint32(v108)
														m.ExcVals[0] = uint64(v109)
														m.ExcPending = 1
													}
												}
												v121 = int32(m.ExcTag)
												v122 = int64(m.ExcVals[0])
												m.ExcPending = 0
												if v121 == int32(1) {
													m.G0 = v10
													v128 = F___cxa_begin_catch(m, int32(v122))
													mBase = m.M
													v131 = m.ExcPending
													if v131 != 0 {
														return int32(0)
													} else {
														v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
														F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
														mBase = m.M
														v138 = m.ExcPending
														if v138 != 0 {
															v139 = int32(m.ExcTag)
															v140 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v10
															F___cxa_end_catch(m)
															mBase = m.M
															v144 = m.ExcPending
															if v144 != 0 {
																m.ExcPending = 0
																m.G0 = v10
																F__ZSt9terminatev(m)
																mBase = m.M
																v150 = m.ExcPending
																if v150 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																{
																	m.ExcTag = uint32(v139)
																	m.ExcVals[0] = uint64(v140)
																	m.ExcPending = 1
																}
																return int32(0)
															}
														} else {
															F___cxa_end_catch(m)
															mBase = m.M
															v153 = m.ExcPending
															if v153 != 0 {
																return int32(0)
															} else {
																m.G0 = v10 + int32(16)
																return l0
															}
														}
													}
												} else {
													m.ExcPending = 1
													return int32(0)
												}
											} else {
												v161 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
												mBase = m.M
												v162 = m.ExcPending
												if v162 != 0 {
													return int32(0)
												} else {
													m.G0 = v10 + int32(16)
													return l0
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
func F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEElsEb(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE9__put_numB8ne200100IbEERS3_T_(m, l0, l1)
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		return v3
	}
}
func F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEElsEy(m *base.Module, l0 int32, l1 int64) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE9__put_numB8ne200100IyEERS3_T_(m, l0, l1)
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		return v3
	}
}
