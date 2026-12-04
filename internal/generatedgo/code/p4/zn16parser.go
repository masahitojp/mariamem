package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN16Parser_templates3OPTI6ParserNS_4OR2CIS1_NS_13OR_CONTAINER2IS1_NS1_16Approximate_tailENS1_12Decimal_tailENS1_4EEEEEEENS_4AND2IS1_NS2_IS1_NS3_IS1_S5_NS1_7IntegerENS1_8FractionEEENS8_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsES9_EENS1_15Integer_elementELN9Tokenizer7TokenIDE0ELm1EEENS0_IS1_NS2_IS1_NS_13OR_CONTAINER3IS1_SA_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENSA_34pDVCLU_signature_Opt_Fraction_bodyENSA_24pDV_Opt_Postfix_currencyEEEEEEESR_EENS0_IS1_NS_11TokenParserIS1_LSI_265EEEEEEESX_EEEC2EPS1_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int64
	_ = v47
	var v49, v49__h uint64
	_, _ = v49, v49__h
	var v52 int32
	_ = v52
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	v6, v6__h = 0x0, 0x0
	v7 = F__ZN16Parser_templates4OR2CI6ParserNS_13OR_CONTAINER2IS1_NS1_16Approximate_tailENS1_12Decimal_tailENS1_4EEEEEEENS_4AND2IS1_NS0_IS1_NS2_IS1_S4_NS1_7IntegerENS1_8FractionEEENS7_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsES8_EENS1_15Integer_elementELN9Tokenizer7TokenIDE0ELm1EEENS_3OPTIS1_NS0_IS1_NS_13OR_CONTAINER3IS1_S9_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENS9_34pDVCLU_signature_Opt_Fraction_bodyENS9_24pDV_Opt_Postfix_currencyEEEEEEESR_EENSJ_IS1_NS_11TokenParserIS1_LSH_265EEEEEEESX_EC2EPS1_(m, l0, l1)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	return v7
L2:
	;
	if base.Ui32(int32(1)) < base.Ui32(v66) {
		goto L1
	} else {
		goto L30
	}
L3:
	;
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v63 != int32(1) {
		goto L1
	} else {
		goto L29
	}
L4:
	;
	v47 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 8))) = v47
	v49, v49__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v7, int32(8), v49, v49__h)
	v52 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4))) = v52
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 36, 8))) = v47
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 8))) = v47
	base.Simd_p_v128_store(m, v7, int32(44), v6, v6__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 60, 4))) = v52
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 72, 8))) = v47
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 64, 8))) = v47
	return v7
L5:
	;
	return int32(0)
L6:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	if v11 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v12) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v44 != 0 {
		goto L1
	} else {
		goto L28
	}
L10:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v39 == int32(0) {
		goto L4
	} else {
		goto L27
	}
L11:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v15) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
	if v18 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
	if v19 != 0 {
		goto L10
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
	if v20 == int32(0) {
		goto L10
	} else {
		goto L17
	}
L16:
	;
	goto L15
L17:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 36, 4)))
	if v23 == int32(0) {
		goto L10
	} else {
		goto L18
	}
L18:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v26) {
		goto L10
	} else {
		goto L19
	}
L19:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 48, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v29) {
		goto L10
	} else {
		goto L20
	}
L20:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 52, 4)))
	if v32 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 56, 4)))
	if v33 != 0 {
		goto L10
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 64, 4)))
	if v34 == int32(0) {
		goto L10
	} else {
		goto L25
	}
L24:
	;
	goto L23
L25:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 72, 4)))
	if v37 != 0 {
		goto L3
	} else {
		goto L26
	}
L26:
	;
	goto L10
L27:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
	v66 = v43
	v67 = v42
	goto L2
L28:
	;
	goto L4
L29:
	;
	v66 = v12
	v67 = v15
	goto L2
L30:
	;
	if base.Ui32(int32(1)) < base.Ui32(v67) {
		goto L1
	} else {
		goto L31
	}
L31:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
	if v72 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
	if v73 != 0 {
		goto L1
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
	if v74 == int32(0) {
		goto L1
	} else {
		goto L36
	}
L35:
	;
	goto L34
L36:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 36, 4)))
	if v77 == int32(0) {
		goto L1
	} else {
		goto L37
	}
L37:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v80) {
		goto L1
	} else {
		goto L38
	}
L38:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 48, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v83) {
		goto L1
	} else {
		goto L39
	}
L39:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 52, 4)))
	if v86 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 56, 4)))
	if v87 != 0 {
		goto L1
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 64, 4)))
	if v88 == int32(0) {
		goto L1
	} else {
		goto L44
	}
L43:
	;
	goto L42
L44:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 72, 4)))
	if v91 == int32(0) {
		goto L1
	} else {
		goto L45
	}
L45:
	;
	base.MemoryFill(m, v7, int32(0), int32(80))
	goto L1
}
func F__ZN16Parser_templates4AND2I6ParserNS1_22Fraction_pDV_signatureENS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsENS1_13Fraction_bodyEEENS1_18Fractional_elementELN9Tokenizer7TokenIDE0ELm0EEEEC2EPS1_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v31 int64
	_ = v31
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int64
	_ = v42
	var v49 int32
	_ = v49
	var v51 int64
	_ = v51
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int64
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v112 int32
	_ = v112
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	v3 = int32(0)
	v17 = m.G0
	v19 = v17 - int32(32)
	m.G0 = v19
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v23 != 0 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v49
	v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v51
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v53 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 8))) = int64(0)
	goto L1
L3:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v29
	v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 8))) = v31
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	F__ZN9Tokenizer9get_tokenEPK15charset_info_st(m, v19+int32(20), l1)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L9
	} else {
		goto L10
	}
L4:
	;
	if v24 != int32(46) {
		goto L2
	} else {
		goto L8
	}
L5:
	;
	v24 = v3
	goto L7
L6:
	;
	v24 = v22
	goto L7
L7:
	;
	switch v24 - int32(68) {
	case 0, 18:
		goto L3
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17:
		goto L2
	default:
		goto L4
	}
L8:
	;
	goto L3
L9:
	;
	return int32(0)
L10:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v40
	v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v42
	goto L1
L11:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))) = uint8(v153)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v159
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v158
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v157
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v156
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v154
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v155
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v174 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L12:
	;
	v153 = int32(1)
	v154 = v3
	v155 = v3
	v156 = v3
	v157 = v3
	v158 = v3
	v159 = v3
	v162 = v3
	goto L11
L13:
	;
	goto L14
L14:
	;
	v58 = l1 + int32(16)
	v63 = v3
	v64 = v3
	v65 = v3
	v66 = v3
	v67 = v3
	v68 = v3
	v71 = v3
	goto L15
L15:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v77 != 0 {
		goto L20
	} else {
		goto L21
	}
L16:
	;
	v147 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v147)
	v153 = v147
	v154 = v63
	v155 = v64
	v156 = v129
	v157 = v130
	v158 = v131
	v159 = v132
	v162 = v133
	goto L11
L17:
	;
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))))
	switch v112 - int32(36) {
	case 0:
		goto L34
	default:
		goto L31
	case 8:
		goto L33
	case 12:
		goto L32
	}
L18:
	;
	if v99&int32(1) != 0 {
		v153 = v99
		v154 = v63
		v155 = v64
		v156 = v65
		v157 = v66
		v158 = v67
		v159 = v68
		v162 = v71
		goto L11
	} else {
		goto L28
	}
L19:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	F__ZN9Tokenizer9get_tokenEPK15charset_info_st(m, v19+int32(20), l1)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L9
	} else {
		goto L26
	}
L20:
	;
	v78 = int32(0)
	goto L22
L21:
	;
	v78 = v76
	goto L22
L22:
	;
	if v78&int32(-2) == int32(262) {
		goto L19
	} else {
		goto L23
	}
L23:
	;
	if v78 == int32(66) {
		goto L19
	} else {
		goto L24
	}
L24:
	;
	if v78 != int32(36) {
		v99 = v77
		goto L18
	} else {
		goto L25
	}
L25:
	;
	goto L19
L26:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4))) = v94
	v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8))) = v96
	if v76 != 0 {
		goto L17
	} else {
		goto L27
	}
L27:
	;
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	v99 = v98
	goto L18
L28:
	;
	if v63 != 0 {
		v153 = v99
		v154 = v63
		v155 = v64
		v156 = v65
		v157 = v66
		v158 = v67
		v159 = v68
		v162 = v71
		goto L11
	} else {
		goto L29
	}
L29:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v105 = int32(0)
	v153 = v105
	v154 = v105
	v155 = v104
	v156 = v105
	v157 = v105
	v158 = v105
	v159 = v105
	v162 = v105
	goto L11
L30:
	;
	if base.Ui32(int32(1)) < base.Ui32(v129) {
		goto L37
	} else {
		goto L38
	}
L31:
	;
	switch v112&int32(223) - int32(66) {
	case 0:
		goto L35
	default:
		v129 = v65
		v130 = v66
		v131 = v67
		v132 = v68
		v133 = v71
		goto L30
	case 5:
		goto L36
	}
L32:
	;
	v129 = v65
	v130 = v66
	v131 = v67
	v132 = v68
	v133 = v71 + int32(1)
	goto L30
L33:
	;
	v129 = v65
	v130 = v66
	v131 = v67 + int32(1)
	v132 = v68
	v133 = v71
	goto L30
L34:
	;
	v129 = v65 + int32(1)
	v130 = v66
	v131 = v67
	v132 = v68
	v133 = v71
	goto L30
L35:
	;
	v129 = v65
	v130 = v66 + int32(1)
	v131 = v67
	v132 = v68
	v133 = v71
	goto L30
L36:
	;
	v129 = v65
	v130 = v66
	v131 = v67
	v132 = v68 + int32(1)
	v133 = v71
	goto L30
L37:
	;
	goto L16
L38:
	;
	if base.Ui32(int32(1)) < base.Ui32(v130) {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	if v132 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v139 = v131
	goto L42
L41:
	;
	v139 = int32(0)
	goto L42
L42:
	;
	if v139 != 0 {
		goto L37
	} else {
		goto L43
	}
L43:
	;
	if v64 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v63 = v87
	v64 = v88
	v65 = v129
	v66 = v130
	v67 = v131
	v68 = v132
	v71 = v133
	goto L15
L45:
	;
	goto L46
L46:
	;
	if v87 == int32(0) {
		v65 = v129
		v66 = v130
		v67 = v131
		v68 = v132
		v71 = v133
		goto L15
	} else {
		goto L47
	}
L47:
	;
	if v63+v64 != v88 {
		goto L37
	} else {
		goto L48
	}
L48:
	;
	v63 = v87 + v63
	v65 = v129
	v66 = v130
	v67 = v131
	v68 = v132
	v71 = v133
	goto L15
L49:
	;
	m.G0 = v19 + int32(32)
	return l0
L50:
	;
	if v153&int32(1) == int32(0) {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	v181 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v181)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
	goto L49
}
func F__ZN16Parser_templates4LISTI21Optimizer_hint_parserNS1_31Hint_param_index_list_containerENS1_16Hint_param_indexELN24Optimizer_hint_tokenizer7TokenIDE44ELm0EEC2EPS1_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int64
	_ = v37
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int64
	_ = v47
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int64
	_ = v73
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	v3 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	v13 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))) = uint8(v13)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l0
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v20 == int32(105) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))) = uint8(v102)
	m.G0 = v11 + int32(32)
	return l0
L2:
	;
	v95 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 1))) = uint8(v95)
	v102 = v95
	goto L1
L3:
	;
	v24 = l1 + int32(12)
	goto L6
L4:
	;
	goto L5
L5:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 1))))
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 33, 1))))
	v102 = (v90 | v91) & int32(1)
	goto L1
L6:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 1))))
	if v33 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v81 != 0 {
		goto L2
	} else {
		goto L22
	}
L8:
	;
	goto L7
L9:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 33, 1))))
	if v34&int32(1) != 0 {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 8)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	F__ZN24Optimizer_hint_tokenizer9get_tokenEPK15charset_info_st(m, v11+int32(20), l1)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(0)
L12:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4))) = v45
	v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 8))) = v47
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = int32(105)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = v37
	v54 = F__ZN21Optimizer_hint_parser25Table_name_list_container3addEPS_ONS_10Table_nameE(m, l0, l1, v11+int32(8))
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	if v54 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v56 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 33, 1))) = uint8(v56)
	v102 = v56
	goto L1
L15:
	;
	goto L16
L16:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v59 != int32(44) {
		v102 = v3
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 1))))
	if v62 != 0 {
		v102 = v3
		goto L1
	} else {
		goto L18
	}
L18:
	;
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 33, 1))))
	if v63&int32(1) != 0 {
		v102 = v3
		goto L1
	} else {
		goto L19
	}
L19:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	F__ZN24Optimizer_hint_tokenizer9get_tokenEPK15charset_info_st(m, v11+int32(20), l1)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L11
	} else {
		goto L20
	}
L20:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4))) = v71
	v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 8))) = v73
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v75 == int32(105) {
		goto L6
	} else {
		goto L21
	}
L21:
	;
	goto L8
L22:
	;
	goto L5
}
