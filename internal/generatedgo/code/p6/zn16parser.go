package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN16Parser_templates3OPTI6ParserNS_4OR2CIS1_NS_13OR_CONTAINER2IS1_NS1_15Unsigned_formatENS1_17Unsigned_currencyENS1_9Format_TMEEENS2_IS1_NS_13OR_CONTAINER3IS1_S5_NS1_15Prefix_currencyENS1_21Currency_prefix_flagsENS1_11ApproximateEEENS_4AND2IS1_NS_11TokenParserIS1_LN9Tokenizer7TokenIDE262EEENS0_IS1_NS2_IS1_NS3_IS1_NS1_16Approximate_tailENS1_12Decimal_tailENS1_4EEEEEEENSD_IS1_NS2_IS1_NS3_IS1_SJ_NS1_7IntegerENS1_8FractionEEENSD_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsESM_EENS1_15Integer_elementELSG_0ELm1EEENS0_IS1_NS2_IS1_NS8_IS1_SN_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENSN_34pDVCLU_signature_Opt_Fraction_bodyENSN_24pDV_Opt_Postfix_currencyEEEEEEES11_EENS0_IS1_NSE_IS1_LSG_265EEEEEEES16_EEEEEENS_4OR4CIS1_SC_NSD_IS1_NSE_IS1_LSG_263EEES19_EENSD_IS1_NSP_IS1_NSQ_IS1_NS1_12LS_containerESA_EENS_11TokenChoiceIS1_NS_16TokenChoiceCond2IS1_LSG_66ELSG_36EEEEELSG_0ELm1EEENS0_IS1_NS2_IS1_NSQ_IS1_SI_SB_EENSD_IS1_NS1_14Zeros_or_ninesES19_EES11_EEEEEENSD_IS1_NS1G_IS1_NS9_4CondEEENS0_IS1_NS2_IS1_NS3_IS1_NS1_20LFlagged_approximateESA_SB_EENS2_IS1_S1L_NSD_IS1_S1M_NS0_IS1_NS2_IS1_SL_NSD_IS1_NS2_IS1_SO_NSD_IS1_SU_NS0_IS1_NSD_IS1_NS1_22Fraction_pDV_signatureENSP_IS1_NSQ_IS1_SR_SW_EENS1_18Fractional_elementELSG_0ELm0EEEEEEEEENSN_3pDVEEES16_EES16_EEEEEES22_EENSD_IS1_NSE_IS1_LSG_66EEENS0_IS1_S28_EEEEEEEEEENS_4AND3IS1_S22_S16_NS0_IS1_NS1G_IS1_NSX_4CondEEEEEEEEEEENS1G_IS1_NS_16TokenChoiceCond3IS1_LSG_259ELSG_260ELSG_261EEEEEEEEC2EPS1_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int64
	_ = v5
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v44 int32
	_ = v44
	var v46 int64
	_ = v46
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int64
	_ = v55
	var v57 int32
	_ = v57
	var v59 int64
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v116 int32
	_ = v116
	var v117 int64
	_ = v117
	var v120 int64
	_ = v120
	var v122 int64
	_ = v122
	var v124 int64
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int64
	_ = v142
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v155 int64
	_ = v155
	var v156 int64
	_ = v156
	var v164 int64
	_ = v164
	var v167, v167__h uint64
	_, _ = v167, v167__h
	var v171, v171__h uint64
	_, _ = v171, v171__h
	var v174 int32
	_ = v174
	var v176 int64
	_ = v176
	var v179 int64
	_ = v179
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v227 int64
	_ = v227
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v276 int64
	_ = v276
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v282 int64
	_ = v282
	var v285 int64
	_ = v285
	var v286 int64
	_ = v286
	var v287 int64
	_ = v287
	var v291, v291__h uint64
	_, _ = v291, v291__h
	var v294 int32
	_ = v294
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v358 int64
	_ = v358
	var v360 int64
	_ = v360
	var v364, v364__h uint64
	_, _ = v364, v364__h
	var v367 int32
	_ = v367
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v411 int32
	_ = v411
	v5 = int64(0)
	v20 = m.G0
	v21 = int32(96)
	v22 = v20 - v21
	m.G0 = v22
	v24 = m.G0
	v26 = v24 - v21
	m.G0 = v26
	v28 = m.G0
	v30 = v28 - v21
	m.G0 = v30
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v32 == int32(262) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = v57
	v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 80, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 8))) = v59
	v62 = v26 + int32(12)
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	if v63 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L2:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 88, 4))) = v44
	v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 80, 8))) = v46
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	F__ZN9Tokenizer9get_tokenEPK15charset_info_st(m, v30, l1)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v35&int32(1) == int32(0) {
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 88, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 80, 8))) = int64(0)
	goto L1
L6:
	;
	goto L5
L7:
	;
	return int32(0)
L8:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v53
	v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v55
	goto L1
L9:
	;
	m.G0 = v30 + int32(96)
	v116 = int32(16786528)
	v117 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786528, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8))) = v117
	v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786528, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 8))) = v120
	v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 8)))
	v124 = int64(base.Ui64(v122) >> (uint(int64(32)) % 64))
	v125 = base.I32_wrap_i64(v124)
	v126 = base.I32_wrap_i64(v122)
	if v124 != int64(0) {
		goto L33
	} else {
		goto L34
	}
L10:
	;
	base.MemoryFill(m, v62, int32(0), int32(80))
	goto L9
L11:
	;
	goto L12
L12:
	;
	v69 = F__ZN16Parser_templates3OPTI6ParserNS_4OR2CIS1_NS_13OR_CONTAINER2IS1_NS1_16Approximate_tailENS1_12Decimal_tailENS1_4EEEEEEENS_4AND2IS1_NS2_IS1_NS3_IS1_S5_NS1_7IntegerENS1_8FractionEEENS8_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsES9_EENS1_15Integer_elementELN9Tokenizer7TokenIDE0ELm1EEENS0_IS1_NS2_IS1_NS_13OR_CONTAINER3IS1_SA_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENSA_34pDVCLU_signature_Opt_Fraction_bodyENSA_24pDV_Opt_Postfix_currencyEEEEEEESR_EENS0_IS1_NS_11TokenParserIS1_LSI_265EEEEEEESX_EEEC2EPS1_(m, v30, l1)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L7
	} else {
		goto L13
	}
L13:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	base.MemoryCopy(m, v62, v69, int32(80))
	if v71 == int32(0) {
		goto L9
	} else {
		goto L14
	}
L14:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	if v76 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v105 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v105)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 8))) = int64(0)
	goto L9
L16:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 20, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v79) {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 24, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v82) {
		goto L15
	} else {
		goto L18
	}
L18:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 28, 4)))
	if v85 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4)))
	if v86 != 0 {
		goto L15
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 40, 4)))
	if v87 == int32(0) {
		goto L15
	} else {
		goto L23
	}
L22:
	;
	goto L21
L23:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 48, 4)))
	if v90 == int32(0) {
		goto L15
	} else {
		goto L24
	}
L24:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 56, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v93) {
		goto L15
	} else {
		goto L25
	}
L25:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 60, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v96) {
		goto L15
	} else {
		goto L26
	}
L26:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 64, 4)))
	if v99 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 68, 4)))
	if v100 != 0 {
		goto L15
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 76, 4)))
	if v101 == int32(0) {
		goto L15
	} else {
		goto L31
	}
L30:
	;
	goto L29
L31:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 84, 4)))
	if v104 != 0 {
		goto L9
	} else {
		goto L32
	}
L32:
	;
	goto L15
L33:
	;
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))))
	if v130 == int32(48) {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	v134 = int32(0)
	goto L35
L35:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 36, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 28, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 24, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 20, 4)))
	if v126 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L36:
	;
	v133 = v125
	goto L38
L37:
	;
	v133 = int32(0)
	goto L38
L38:
	;
	v134 = v133
	goto L35
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 36, 4))) = v136
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 4))) = v137
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 28, 4))) = v138
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = v139
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4))) = v134 + v135
	v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 44, 8))) = v164
	base.Simd_p_fx429(m, v26, v22)
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 84, 4))) = v174
	v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 84, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 88, 8))) = v176
	v179 = v155 & int64(4294967295)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 8))) = v179 | v156<<(uint(int64(32))%64)
	if base.I32_wrap_i64(v117) == int32(0) {
		goto L48
	} else {
		goto L49
	}
L40:
	;
	v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 8)))
	v155 = v142
	v156 = int64(base.Ui64(v142) >> (uint(int64(32)) % 64))
	goto L39
L41:
	;
	goto L42
L42:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 4)))
	if v145 == int32(0) {
		v155 = v122
		v156 = v124
		goto L39
	} else {
		goto L43
	}
L43:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
	if v149 == v125+v126 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v152 = v145
	goto L46
L45:
	;
	v152 = int32(0)
	goto L46
L46:
	;
	v155 = v122
	v156 = base.I64_extend_i32_u(v152 + v125)
	goto L39
L47:
	;
	v221 = int32(96)
	m.G0 = v26 + v221
	base.MemoryCopy(m, l0, v22, v221)
	v227 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786528, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = v227
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v229 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L48:
	;
	v217 = F__ZN16Parser_templates4OR4CI6ParserNS_13OR_CONTAINER3IS1_NS1_17Unsigned_currencyENS1_15Prefix_currencyENS1_21Currency_prefix_flagsENS1_11ApproximateEEENS_4AND2IS1_NS_11TokenParserIS1_LN9Tokenizer7TokenIDE263EEENS_3OPTIS1_NS_4OR2CIS1_NS_13OR_CONTAINER2IS1_NS1_16Approximate_tailENS1_12Decimal_tailENS1_4EEEEEEENS8_IS1_NSE_IS1_NSF_IS1_SH_NS1_7IntegerENS1_8FractionEEENS8_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsESK_EENS1_15Integer_elementELSB_0ELm1EEENSD_IS1_NSE_IS1_NS2_IS1_SL_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENSL_34pDVCLU_signature_Opt_Fraction_bodyENSL_24pDV_Opt_Postfix_currencyEEEEEEESZ_EENSD_IS1_NS9_IS1_LSB_265EEEEEEES14_EEEEEENS8_IS1_NSN_IS1_NSO_IS1_NS1_12LS_containerES5_EENS_11TokenChoiceIS1_NS_16TokenChoiceCond2IS1_LSB_66ELSB_36EEEEELSB_0ELm1EEENSD_IS1_NSE_IS1_NSO_IS1_SG_S6_EENS8_IS1_NS1_14Zeros_or_ninesES17_EESZ_EEEEEENS8_IS1_NS1B_IS1_NS4_4CondEEENSD_IS1_NSE_IS1_NSF_IS1_NS1_20LFlagged_approximateES5_S6_EENSE_IS1_S1G_NS8_IS1_S1H_NSD_IS1_NSE_IS1_SJ_NS8_IS1_NSE_IS1_SM_NS8_IS1_SS_NSD_IS1_NS8_IS1_NS1_22Fraction_pDV_signatureENSN_IS1_NSO_IS1_SP_SU_EENS1_18Fractional_elementELSB_0ELm0EEEEEEEEENSL_3pDVEEES14_EES14_EEEEEES1X_EENS8_IS1_NS9_IS1_LSB_66EEENSD_IS1_S23_EEEEEEEEEENS_4AND3IS1_S1X_S14_NSD_IS1_NS1B_IS1_NSV_4CondEEEEEEEEC2EPS1_(m, v26, l1)
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L7
	} else {
		goto L68
	}
L49:
	;
	if v120&int64(4294967295) == int64(0) {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	if v179 == int64(0) {
		goto L48
	} else {
		goto L51
	}
L51:
	;
	if base.Ui32(int32(1)) < base.Ui32(v139) {
		goto L48
	} else {
		goto L52
	}
L52:
	;
	if base.Ui32(int32(1)) < base.Ui32(v138) {
		goto L48
	} else {
		goto L53
	}
L53:
	;
	if v136 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v198 = v137
	goto L56
L55:
	;
	v198 = int32(0)
	goto L56
L56:
	;
	if v198 != 0 {
		goto L48
	} else {
		goto L57
	}
L57:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 44, 4)))
	if v199 == int32(0) {
		goto L48
	} else {
		goto L58
	}
L58:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 52, 4)))
	if v202 == int32(0) {
		goto L48
	} else {
		goto L59
	}
L59:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 60, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v205) {
		goto L48
	} else {
		goto L60
	}
L60:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 64, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v208) {
		goto L48
	} else {
		goto L61
	}
L61:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 68, 4)))
	if v211 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 72, 4)))
	if v212 != 0 {
		goto L48
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 80, 4)))
	if v213 == int32(0) {
		goto L48
	} else {
		goto L66
	}
L65:
	;
	goto L64
L66:
	;
	if base.I32_wrap_i64(v176) != 0 {
		goto L47
	} else {
		goto L67
	}
L67:
	;
	goto L48
L68:
	;
	base.MemoryCopy(m, v22, v217, int32(96))
	goto L47
L69:
	;
	m.G0 = v22 + int32(96)
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v311 == int32(0) {
		goto L99
	} else {
		goto L100
	}
L70:
	;
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v270 != 0 {
		v286 = v227
		v287 = v5
		goto L91
	} else {
		goto L92
	}
L71:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v232 == int32(0) {
		goto L70
	} else {
		goto L72
	}
L72:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v235 == int32(0) {
		goto L70
	} else {
		goto L73
	}
L73:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v238) {
		goto L70
	} else {
		goto L74
	}
L74:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v241) {
		goto L70
	} else {
		goto L75
	}
L75:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v244 != 0 {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v245 != 0 {
		goto L70
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v246 == int32(0) {
		goto L70
	} else {
		goto L80
	}
L79:
	;
	goto L78
L80:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v249 == int32(0) {
		goto L70
	} else {
		goto L81
	}
L81:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v252) {
		goto L70
	} else {
		goto L82
	}
L82:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v255) {
		goto L70
	} else {
		goto L83
	}
L83:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v258 != 0 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v259 != 0 {
		goto L70
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v260 == int32(0) {
		goto L70
	} else {
		goto L88
	}
L87:
	;
	goto L86
L88:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v263 == int32(0) {
		goto L70
	} else {
		goto L89
	}
L89:
	;
	if v227&int64(4294967295) != int64(0) {
		goto L69
	} else {
		goto L90
	}
L90:
	;
	goto L70
L91:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v286
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v286
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v286
	v291, v291__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(24), v291, v291__h)
	v294 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v294
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v286
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 8))) = v286
	base.Simd_p_v128_store(m, l0, int32(60), v291, v291__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v294
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = v287
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = v286
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8))) = v286
	goto L69
L92:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if base.Ui32(v271-int32(262)) < base.Ui32(int32(-3)) {
		v286 = v227
		v287 = v5
		goto L91
	} else {
		goto L93
	}
L93:
	;
	v276 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	F__ZN9Tokenizer9get_tokenEPK15charset_info_st(m, v22, l1)
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L7
	} else {
		goto L94
	}
L94:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v280
	v282 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v282
	v285 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786528, 0, 8)))
	v286 = v285
	v287 = v276
	goto L91
L95:
	;
	return l0
L96:
	;
	if base.Ui32(int32(1)) < base.Ui32(v384) {
		goto L95
	} else {
		goto L124
	}
L97:
	;
	v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v380 != int32(1) {
		goto L95
	} else {
		goto L123
	}
L98:
	;
	v358 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))))
	v360 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786528, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v360
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v358
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v358
	v364, v364__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(24), v364, v364__h)
	v367 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v367
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v358
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 8))) = v358
	base.Simd_p_v128_store(m, l0, int32(60), v364, v364__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v367
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = v358
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = v360
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8))) = v358
	return l0
L99:
	;
	v355 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v355 != 0 {
		goto L95
	} else {
		goto L122
	}
L100:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v314 == int32(0) {
		goto L99
	} else {
		goto L101
	}
L101:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v317 == int32(0) {
		goto L99
	} else {
		goto L102
	}
L102:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v320) {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v350 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v350 == int32(0) {
		goto L98
	} else {
		goto L121
	}
L104:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v323) {
		goto L103
	} else {
		goto L105
	}
L105:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v326 != 0 {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v327 != 0 {
		goto L103
	} else {
		goto L109
	}
L107:
	;
	goto L108
L108:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v328 == int32(0) {
		goto L103
	} else {
		goto L110
	}
L109:
	;
	goto L108
L110:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v331 == int32(0) {
		goto L103
	} else {
		goto L111
	}
L111:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v334) {
		goto L103
	} else {
		goto L112
	}
L112:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v337) {
		goto L103
	} else {
		goto L113
	}
L113:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v340 != 0 {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v341 != 0 {
		goto L103
	} else {
		goto L117
	}
L115:
	;
	goto L116
L116:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v342 == int32(0) {
		goto L103
	} else {
		goto L118
	}
L117:
	;
	goto L116
L118:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v345 == int32(0) {
		goto L103
	} else {
		goto L119
	}
L119:
	;
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v348 != 0 {
		goto L97
	} else {
		goto L120
	}
L120:
	;
	goto L103
L121:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v383 = v353
	v384 = v354
	goto L96
L122:
	;
	goto L98
L123:
	;
	v383 = v323
	v384 = v320
	goto L96
L124:
	;
	if base.Ui32(int32(1)) < base.Ui32(v383) {
		goto L95
	} else {
		goto L125
	}
L125:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v389 != 0 {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v390 != 0 {
		goto L95
	} else {
		goto L129
	}
L127:
	;
	goto L128
L128:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v391 == int32(0) {
		goto L95
	} else {
		goto L130
	}
L129:
	;
	goto L128
L130:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v394 == int32(0) {
		goto L95
	} else {
		goto L131
	}
L131:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v397) {
		goto L95
	} else {
		goto L132
	}
L132:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v400) {
		goto L95
	} else {
		goto L133
	}
L133:
	;
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v403 != 0 {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v404 != 0 {
		goto L95
	} else {
		goto L137
	}
L135:
	;
	goto L136
L136:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v405 == int32(0) {
		goto L95
	} else {
		goto L138
	}
L137:
	;
	goto L136
L138:
	;
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v408 == int32(0) {
		goto L95
	} else {
		goto L139
	}
L139:
	;
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v411 == int32(0) {
		goto L95
	} else {
		goto L140
	}
L140:
	;
	base.MemoryFill(m, l0, int32(0), int32(104))
	goto L95
}
func F__ZN16Parser_templates4OR2CI6ParserNS_13OR_CONTAINER3IS1_NS1_8FractionENS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENS3_34pDVCLU_signature_Opt_Fraction_bodyENS3_24pDV_Opt_Postfix_currencyEEC2EPS1_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v46 int32
	_ = v46
	var v48 int64
	_ = v48
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int64
	_ = v59
	var v65 int32
	_ = v65
	var v67 int64
	_ = v67
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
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
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int64
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v132 int32
	_ = v132
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v199 int32
	_ = v199
	var v206 int32
	_ = v206
	var v215 int64
	_ = v215
	var v217 int64
	_ = v217
	var v220, v220__h uint64
	_, _ = v220, v220__h
	var v223 int32
	_ = v223
	var v226 int64
	_ = v226
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v279 int64
	_ = v279
	var v281 int32
	_ = v281
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v322 int64
	_ = v322
	var v323 int64
	_ = v323
	var v325 int32
	_ = v325
	var v327, v327__h uint64
	_, _ = v327, v327__h
	var v334 int64
	_ = v334
	var v336 int64
	_ = v336
	var v339, v339__h uint64
	_, _ = v339, v339__h
	var v342 int32
	_ = v342
	var v344 int64
	_ = v344
	v3 = int32(0)
	v22 = m.G0
	v24 = v22 - int32(80)
	m.G0 = v24
	v27 = v24 + int32(8)
	v28 = m.G0
	v30 = v28 - int32(32)
	m.G0 = v30
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v34 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = v65
	v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 8))) = v67
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
	if v69 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 8))) = int64(0)
	goto L1
L3:
	;
	v35 = v3
	goto L5
L4:
	;
	v35 = v33
	goto L5
L5:
	;
	v37 = v35 - int32(67)
	if base.Ui32(int32(18)) < base.Ui32(v37) {
		goto L2
	} else {
		goto L6
	}
L6:
	;
	if int32(1)<<(uint(v37)%32)&int32(262657) == int32(0) {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 4))) = v46
	v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 8))) = v48
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	F__ZN9Tokenizer9get_tokenEPK15charset_info_st(m, v30+int32(20), l1)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return int32(0)
L9:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v57
	v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 20, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v59
	goto L1
L10:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 40, 1))) = uint8(v172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 36, 4))) = v185
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 32, 4))) = v183
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 28, 4))) = v182
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4))) = v181
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4))) = v180
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4))) = v173
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4))) = v179
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
	if v199 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L11:
	;
	v172 = int32(1)
	v173 = v3
	v179 = v3
	v180 = v3
	v181 = v3
	v182 = v3
	v183 = v3
	v185 = v3
	goto L10
L12:
	;
	goto L13
L13:
	;
	v74 = l1 + int32(16)
	v78 = v3
	v84 = v3
	v85 = v3
	v86 = v3
	v87 = v3
	v88 = v3
	v90 = v3
	goto L14
L14:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v98 != 0 {
		goto L19
	} else {
		goto L20
	}
L15:
	;
	v167 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v167)
	v172 = v167
	v173 = v78
	v179 = v84
	v180 = v149
	v181 = v150
	v182 = v151
	v183 = v152
	v185 = v153
	goto L10
L16:
	;
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))))
	switch v132 - int32(36) {
	case 0:
		goto L33
	default:
		goto L30
	case 8:
		goto L32
	case 12:
		goto L31
	}
L17:
	;
	if v120&int32(1) != 0 {
		v172 = v120
		v173 = v78
		v179 = v84
		v180 = v85
		v181 = v86
		v182 = v87
		v183 = v88
		v185 = v90
		goto L10
	} else {
		goto L27
	}
L18:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	F__ZN9Tokenizer9get_tokenEPK15charset_info_st(m, v30+int32(20), l1)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L8
	} else {
		goto L25
	}
L19:
	;
	v99 = int32(0)
	goto L21
L20:
	;
	v99 = v97
	goto L21
L21:
	;
	if v99&int32(-2) == int32(262) {
		goto L18
	} else {
		goto L22
	}
L22:
	;
	if v99 == int32(66) {
		goto L18
	} else {
		goto L23
	}
L23:
	;
	if v99 != int32(36) {
		v120 = v98
		goto L17
	} else {
		goto L24
	}
L24:
	;
	goto L18
L25:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4))) = v115
	v117 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 20, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 8))) = v117
	if v97 != 0 {
		goto L16
	} else {
		goto L26
	}
L26:
	;
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	v120 = v119
	goto L17
L27:
	;
	if v78 != 0 {
		v172 = v120
		v173 = v78
		v179 = v84
		v180 = v85
		v181 = v86
		v182 = v87
		v183 = v88
		v185 = v90
		goto L10
	} else {
		goto L28
	}
L28:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v125 = int32(0)
	v172 = v125
	v173 = v125
	v179 = v124
	v180 = v125
	v181 = v125
	v182 = v125
	v183 = v125
	v185 = v125
	goto L10
L29:
	;
	if base.Ui32(int32(1)) < base.Ui32(v149) {
		goto L36
	} else {
		goto L37
	}
L30:
	;
	switch v132&int32(223) - int32(66) {
	case 0:
		goto L34
	default:
		v149 = v85
		v150 = v86
		v151 = v87
		v152 = v88
		v153 = v90
		goto L29
	case 5:
		goto L35
	}
L31:
	;
	v149 = v85
	v150 = v86
	v151 = v87
	v152 = v88
	v153 = v90 + int32(1)
	goto L29
L32:
	;
	v149 = v85
	v150 = v86
	v151 = v87 + int32(1)
	v152 = v88
	v153 = v90
	goto L29
L33:
	;
	v149 = v85 + int32(1)
	v150 = v86
	v151 = v87
	v152 = v88
	v153 = v90
	goto L29
L34:
	;
	v149 = v85
	v150 = v86 + int32(1)
	v151 = v87
	v152 = v88
	v153 = v90
	goto L29
L35:
	;
	v149 = v85
	v150 = v86
	v151 = v87
	v152 = v88 + int32(1)
	v153 = v90
	goto L29
L36:
	;
	goto L15
L37:
	;
	if base.Ui32(int32(1)) < base.Ui32(v150) {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	if v152 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v159 = v151
	goto L41
L40:
	;
	v159 = int32(0)
	goto L41
L41:
	;
	if v159 != 0 {
		goto L36
	} else {
		goto L42
	}
L42:
	;
	if v84 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v78 = v108
	v84 = v109
	v85 = v149
	v86 = v150
	v87 = v151
	v88 = v152
	v90 = v153
	goto L14
L44:
	;
	goto L45
L45:
	;
	if v108 == int32(0) {
		v85 = v149
		v86 = v150
		v87 = v151
		v88 = v152
		v90 = v153
		goto L14
	} else {
		goto L46
	}
L46:
	;
	if v78+v84 != v109 {
		goto L36
	} else {
		goto L47
	}
L47:
	;
	v78 = v108 + v78
	v85 = v149
	v86 = v150
	v87 = v151
	v88 = v152
	v90 = v153
	goto L14
L48:
	;
	m.G0 = v30 + int32(32)
	v215 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v215
	v217 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v217
	base.Simd_p_fx591(m, v27, l0)
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v223
	v226 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786528, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 8))) = v226
	if base.I32_wrap_i64(v215) == int32(0) {
		goto L52
	} else {
		goto L53
	}
L49:
	;
	if v172&int32(1) == int32(0) {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v206 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v206)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 8))) = int64(0)
	goto L48
L51:
	;
	m.G0 = v24 + int32(80)
	return l0
L52:
	;
	v245 = F__ZN16Parser_templates4AND2I6ParserNS1_22Fraction_pDV_signatureENS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsENS1_13Fraction_bodyEEENS1_18Fractional_elementELN9Tokenizer7TokenIDE0ELm0EEEEC2EPS1_(m, v24+int32(8), l1)
	mBase = m.M
	v246 = m.ExcPending
	if v246 != 0 {
		goto L8
	} else {
		goto L63
	}
L53:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v231 == int32(0) {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v234) {
		goto L52
	} else {
		goto L55
	}
L55:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v237) {
		goto L52
	} else {
		goto L56
	}
L56:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v240 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v241 != 0 {
		goto L52
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	if base.I32_wrap_i64(v226) != 0 {
		goto L51
	} else {
		goto L61
	}
L60:
	;
	goto L59
L61:
	;
	goto L52
L62:
	;
	v311 = l0 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 48, 4))) = v309
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 44, 4))) = v308
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 8, 4)))
	if v314 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L63:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 8, 4)))
	if v247 != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 40, 1))))
	if v248&int32(1) != 0 {
		v307 = v3
		v308 = v3
		v309 = v3
		goto L62
	} else {
		goto L67
	}
L65:
	;
	v301 = v3
	goto L66
L66:
	;
	v303 = int32(0)
	v307 = v303
	v308 = v301
	v309 = v303
	goto L62
L67:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v253 != 0 {
		goto L70
	} else {
		goto L71
	}
L68:
	;
	v292 = int32(1)
	if v281&v292 == int32(0) {
		v307 = v292
		v308 = v271
		v309 = v270
		goto L62
	} else {
		goto L83
	}
L69:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v307 = int32(1)
	v308 = v289
	v309 = int32(0)
	goto L62
L70:
	;
	v254 = int32(0)
	goto L72
L71:
	;
	v254 = v252
	goto L72
L72:
	;
	v256 = v254 - int32(67)
	if int32(1)<<(uint(v256)%32)&int32(262657) != 0 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v264 = base.B2i32(base.Ui32(v256) <= base.Ui32(int32(18)))
	goto L75
L74:
	;
	v264 = int32(0)
	goto L75
L75:
	;
	if v264 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v267 = int32(0)
	if v253 == v267 {
		goto L69
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	F__ZN9Tokenizer9get_tokenEPK15charset_info_st(m, v24+int32(68), l1)
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L8
	} else {
		goto L80
	}
L79:
	;
	v307 = v267
	v308 = v3
	v309 = v3
	goto L62
L80:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v277
	v279 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 68, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v279
	v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v252 != 0 {
		goto L68
	} else {
		goto L81
	}
L81:
	;
	if v281&int32(1) != 0 {
		v307 = int32(0)
		v308 = v271
		v309 = v270
		goto L62
	} else {
		goto L82
	}
L82:
	;
	goto L69
L83:
	;
	v301 = int32(0)
	goto L66
L84:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v334
	v336 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 12, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 8))) = v336
	base.Simd_p_fx299(m, v245, v311)
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 24, 4))) = v342
	v344 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 44, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 8))) = v344
	goto L51
L85:
	;
	v323 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 8))) = v323
	v325 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v325)
	v327, v327__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v245, int32(8), v327, v327__h)
	base.Simd_p_v128_store(m, v245, int32(24), v327, v327__h)
	v334 = v323
	goto L84
L86:
	;
	v322 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 8)))
	v334 = v322
	goto L84
L87:
	;
	v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 40, 1))))
	if v317&int32(1) != 0 {
		goto L86
	} else {
		goto L88
	}
L88:
	;
	if v307 == int32(0) {
		goto L85
	} else {
		goto L89
	}
L89:
	;
	goto L86
}
