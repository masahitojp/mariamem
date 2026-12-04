package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z9get_fieldP11st_mem_rootP5Field(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int64
	_ = v17
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int64
	_ = v26
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v10 != 0 {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4)))
		v16 = v11
	} else {
		v12 = m.G1
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(372))), 0, 4)))
		v16 = v15
	}
	v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1880, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1880, 8))) = v17 & int64(-2147483649)
	F__ZN5Field22val_lex_string_strmakeEP11st_mem_root(m, v8+int32(8), l1, l0)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		v25 = int32(m.ExcTag)
		v26 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v8
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1880, 8))) = v17
		{
			m.ExcTag = uint32(v25)
			m.ExcVals[0] = uint64(v26)
			m.ExcPending = 1
		}
		return int32(0)
	} else {
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1880, 8))) = v17
		m.G0 = v8 + int32(16)
		if v34 != 0 {
			v40 = v33
		} else {
			v40 = int32(0)
		}
		return v40
	}
}
func F__Z9heap_initPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = int32(12962)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = int32(12963)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = int32(12964)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = int32(12965)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(4)
	return int32(0)
}
func F__Z9pars_funcPvS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = F__ZL13pars_func_lowiPv(m, v3, l1)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F__Z9rbt_firstPK8ib_rbt_t(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v8 = int32(0)
	v9 = v6
	for {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
		if v12 != v5 {
			v8 = v12
			v9 = v12
			continue
		} else {
			break
		}
		break
	}
	return v8
}
func F__Z9rec_printRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEEPKhmPKt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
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
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 2))))
	v16 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))))
	v18 = base.B2i32(int32(0) <= v16)
	if int32(0) <= v16 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v19 = int32(8785598)
	goto L3
L2:
	;
	v19 = int32(8785590)
	goto L3
L3:
	;
	if int32(0) <= v16 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v22 = int32(6)
	goto L6
L5:
	;
	v22 = int32(14)
	goto L6
L6:
	;
	v23 = F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m, l0, v19, v22)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return
L8:
	;
	v27 = F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m, v23, int32(8801733), int32(11))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v29 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100ItEERS3_T_(m, v27, l2)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	v33 = F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m, v29, int32(8930938), int32(2))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L7
	} else {
		goto L11
	}
L11:
	;
	v35 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100ItEERS3_T_(m, v33, v13)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L7
	} else {
		goto L12
	}
L12:
	;
	v39 = F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m, v35, int32(8407448), int32(11))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L7
	} else {
		goto L13
	}
L13:
	;
	if v13 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v239 = F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m, l0, int32(8407428), int32(1))
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L7
	} else {
		goto L65
	}
L15:
	;
	v44 = l3 + int32(6)
	v45 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 2))))
	v46 = int32(49152)
	v47 = v45 & v46
	if v47 != v46 {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	if v13 == int32(1) {
		goto L14
	} else {
		goto L38
	}
L17:
	;
	v61 = v45 & int32(16383)
	if v45&int32(49152) != int32(16384) {
		goto L24
	} else {
		goto L25
	}
L18:
	;
	if v47 != int32(32768) {
		goto L17
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v58 = F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m, l0, int32(8728568), int32(7))
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L7
	} else {
		goto L23
	}
L21:
	;
	v54 = F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m, l0, int32(8761110), int32(4))
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L7
	} else {
		goto L22
	}
L22:
	;
	goto L16
L23:
	;
	goto L16
L24:
	;
	v66 = int32(91)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 14, 1))) = uint8(v66)
	v71 = F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m, l0, v11+int32(14), int32(1))
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L7
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v84 = int32(91)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 11, 1))) = uint8(v84)
	v89 = F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m, l0, v11+int32(11), int32(1))
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L7
	} else {
		goto L31
	}
L27:
	;
	v73 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100ItEERS3_T_(m, v71, v61)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L7
	} else {
		goto L28
	}
L28:
	;
	v75 = int32(93)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))) = uint8(v75)
	v80 = F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m, v73, v11+int32(15), int32(1))
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L7
	} else {
		goto L29
	}
L29:
	;
	F__Z12ut_print_bufRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEEPKvm(m, l0, l1, v61)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L7
	} else {
		goto L30
	}
L30:
	;
	goto L16
L31:
	;
	v92 = v61 - int32(20)
	v93 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100ItEERS3_T_(m, v89, v92)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L7
	} else {
		goto L32
	}
L32:
	;
	v95 = int32(43)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 1))) = uint8(v95)
	v100 = F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m, v93, v11+int32(12), int32(1))
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L7
	} else {
		goto L33
	}
L33:
	;
	v103 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100ItEERS3_T_(m, v100, int32(20))
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L7
	} else {
		goto L34
	}
L34:
	;
	v105 = int32(93)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 13, 1))) = uint8(v105)
	v110 = F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m, v103, v11+int32(13), int32(1))
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L7
	} else {
		goto L35
	}
L35:
	;
	F__Z12ut_print_bufRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEEPKvm(m, l0, l1, v92)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L7
	} else {
		goto L36
	}
L36:
	;
	F__Z16ut_print_buf_hexRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEEPKvm(m, l0, l1+v92)
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L7
	} else {
		goto L37
	}
L37:
	;
	goto L16
L38:
	;
	v126 = v44
	v129 = v13 - int32(1)
	goto L39
L39:
	;
	v131 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 10, 1))) = uint8(v131)
	v136 = F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m, l0, v11+int32(10), int32(1))
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L7
	} else {
		goto L41
	}
L40:
	;
	goto L14
L41:
	;
	v139 = v126 + int32(2)
	v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 2))))
	v142 = v140 & int32(49152)
	if v142 == int32(32768) {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	v228 = v129 - int32(1)
	if v228 != 0 {
		v126 = v139
		v129 = v228
		goto L39
	} else {
		goto L64
	}
L43:
	;
	v167 = l1 + v151
	v168 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 2))))
	if v168&int32(49152) == int32(16384) {
		goto L50
	} else {
		goto L51
	}
L44:
	;
	v165 = F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m, l0, int32(8761110), int32(4))
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L7
	} else {
		goto L49
	}
L45:
	;
	if v142 == int32(49152) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v159 = F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m, l0, int32(8728568), int32(7))
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L7
	} else {
		goto L48
	}
L47:
	;
	v147 = int32(16383)
	v149 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 2))))
	v151 = v149 & v147
	v152 = v140&v147 - v151
	switch v152 + int32(2) {
	case 0:
		goto L46
	case 1:
		goto L44
	default:
		goto L43
	}
L48:
	;
	goto L42
L49:
	;
	goto L42
L50:
	;
	v173 = int32(91)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 11, 1))) = uint8(v173)
	v178 = F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m, l0, v11+int32(11), int32(1))
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L7
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	v206 = int32(91)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 14, 1))) = uint8(v206)
	v211 = F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m, l0, v11+int32(14), int32(1))
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L7
	} else {
		goto L60
	}
L53:
	;
	v181 = v152 - int32(20)
	v182 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100ItEERS3_T_(m, v178, v181)
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L7
	} else {
		goto L54
	}
L54:
	;
	v184 = int32(43)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 1))) = uint8(v184)
	v189 = F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m, v182, v11+int32(12), int32(1))
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L7
	} else {
		goto L55
	}
L55:
	;
	v192 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100ItEERS3_T_(m, v189, int32(20))
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L7
	} else {
		goto L56
	}
L56:
	;
	v194 = int32(93)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 13, 1))) = uint8(v194)
	v199 = F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m, v192, v11+int32(13), int32(1))
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L7
	} else {
		goto L57
	}
L57:
	;
	F__Z12ut_print_bufRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEEPKvm(m, l0, v167, v181)
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L7
	} else {
		goto L58
	}
L58:
	;
	F__Z16ut_print_buf_hexRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEEPKvm(m, l0, v181+v167)
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L7
	} else {
		goto L59
	}
L59:
	;
	goto L42
L60:
	;
	v213 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100ItEERS3_T_(m, v211, v152)
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L7
	} else {
		goto L61
	}
L61:
	;
	v215 = int32(93)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))) = uint8(v215)
	v220 = F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m, v213, v11+int32(15), int32(1))
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L7
	} else {
		goto L62
	}
L62:
	;
	F__Z12ut_print_bufRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEEPKvm(m, l0, v167, v152)
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L7
	} else {
		goto L63
	}
L63:
	;
	goto L42
L64:
	;
	goto L40
L65:
	;
	m.G0 = v11 + int32(16)
	return
}
func F__Z9tdc_purgeb(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v83 int32
	_ = v83
	if l0 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v83 = F___pthread_mutex_unlock(m, int32(27751920))
	mBase = m.M
	return
L2:
	;
	v5 = F___pthread_mutex_lock(m, int32(27751920))
	mBase = m.M
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770616, 0, 4)))
	if v7 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v38 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27752064), int32(0), 4)))))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751896, 0, 4)))
	if base.Ui32(v40) < base.Ui32(v38) {
		goto L19
	} else {
		goto L20
	}
L5:
	;
	v10 = v7
	goto L6
L6:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 484, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 480, 4)))
	if v14 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L1
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v14
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 480, 8))) = int64(0)
	v22 = v10 + int32(400)
	v23 = F___pthread_mutex_lock(m, v22)
	mBase = m.M
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 488, 4)))
	if v24 != 0 {
		goto L13
	} else {
		goto L14
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 484, 4))) = v13
	goto L8
L10:
	;
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770612, 0, 4))) = v13
	goto L8
L12:
	;
	v33 = F___pthread_mutex_lock(m, int32(27751920))
	mBase = m.M
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770616, 0, 4)))
	if v35 != 0 {
		v10 = v35
		goto L6
	} else {
		goto L18
	}
L13:
	;
	v25 = F___pthread_mutex_unlock(m, v22)
	mBase = m.M
	v27 = F___pthread_mutex_unlock(m, int32(27751920))
	mBase = m.M
	goto L12
L14:
	;
	goto L15
L15:
	;
	v29 = F___pthread_mutex_unlock(m, int32(27751920))
	mBase = m.M
	F__ZL26tdc_delete_share_from_hashP11TDC_element(m, v10)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	return
L17:
	;
	goto L12
L18:
	;
	goto L7
L19:
	;
	goto L22
L20:
	;
	goto L21
L21:
	;
	return
L22:
	;
	v46 = F___pthread_mutex_lock(m, int32(27751920))
	mBase = m.M
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770616, 0, 4)))
	if v48 == int32(0) {
		goto L1
	} else {
		goto L24
	}
L23:
	;
	goto L21
L24:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 484, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 480, 4)))
	if v52 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4))) = v52
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 480, 8))) = int64(0)
	v60 = v48 + int32(400)
	v61 = F___pthread_mutex_lock(m, v60)
	mBase = m.M
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 488, 4)))
	if v62 != 0 {
		goto L30
	} else {
		goto L31
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 484, 4))) = v51
	goto L25
L27:
	;
	goto L28
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770612, 0, 4))) = v51
	goto L25
L29:
	;
	v72 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27752064), int32(0), 4)))))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751896, 0, 4)))
	if base.Ui32(v74) < base.Ui32(v72) {
		goto L22
	} else {
		goto L34
	}
L30:
	;
	v63 = F___pthread_mutex_unlock(m, v60)
	mBase = m.M
	v65 = F___pthread_mutex_unlock(m, int32(27751920))
	mBase = m.M
	goto L29
L31:
	;
	goto L32
L32:
	;
	v67 = F___pthread_mutex_unlock(m, int32(27751920))
	mBase = m.M
	F__ZL26tdc_delete_share_from_hashP11TDC_element(m, v48)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L16
	} else {
		goto L33
	}
L33:
	;
	goto L29
L34:
	;
	goto L23
}
