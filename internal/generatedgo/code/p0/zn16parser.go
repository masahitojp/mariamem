package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN16Parser_templates4LISTI21Optimizer_hint_parserNS1_31Hint_param_table_list_containerENS1_16Hint_param_tableELN24Optimizer_hint_tokenizer7TokenIDE44ELm0EEC2EPS1_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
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
	var v53 int32
	_ = v53
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v57 int32
	_ = v57
	var v58, v58__h uint64
	_, _ = v58, v58__h
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int64
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v144 int32
	_ = v144
	v3 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(48)
	m.G0 = v12
	v14 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))) = uint8(v14)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l0
	v21 = F__ZN16Parser_templates4AND2I21Optimizer_hint_parserNS1_10Table_nameENS1_11Opt_qb_nameEEC2EPS1_(m, v12, l1)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))) = uint8(v144)
	m.G0 = v12 + int32(48)
	return l0
L2:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v127 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L3:
	;
	return int32(0)
L4:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	if v25 == int32(0) {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v29 = l1 + int32(12)
	goto L6
L6:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4)))
	if v39 == int32(0) {
		goto L2
	} else {
		goto L8
	}
L7:
	;
	goto L2
L8:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 32, 4)))
	if v42 == int32(0) {
		goto L2
	} else {
		goto L9
	}
L9:
	;
	v45 = m.G0
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 20, 4)))
	v49 = F_alloc_root(m, v47, int32(36))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L3
	} else {
		goto L11
	}
L10:
	;
	if v95 != 0 {
		goto L23
	} else {
		goto L24
	}
L11:
	;
	if v49 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 32, 4))) = v51
	v53 = int32(16)
	v57 = int32(0)
	base.Simd_p_fx42(m, v21, v49)
	goto L15
L13:
	;
	v93 = int32(1)
	goto L14
L14:
	;
	v95 = v93
	goto L10
L15:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 20, 4)))
	v64 = F_alloc_root(m, v62, int32(8))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	if v64 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L17:
	;
	m.ExcPending = 0
	m.G0 = v45
	F__ZSt9terminatev(m)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L3
	} else {
		goto L19
	}
L18:
	;
	goto L16
L19:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L20:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = int32(0)
	v95 = int32(1)
	goto L10
L21:
	;
	goto L22
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4))) = v49
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4))) = int32(18584248)
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4))) = v64
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v84
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v86 + int32(1)
	v93 = int32(0)
	goto L14
L23:
	;
	v96 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 33, 1))) = uint8(v96)
	v144 = v96
	goto L1
L24:
	;
	goto L25
L25:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v99 != int32(44) {
		v144 = v3
		goto L1
	} else {
		goto L26
	}
L26:
	;
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 1))))
	if v102 != 0 {
		v144 = v3
		goto L1
	} else {
		goto L27
	}
L27:
	;
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 33, 1))))
	if v103&int32(1) != 0 {
		v144 = v3
		goto L1
	} else {
		goto L28
	}
L28:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	F__ZN24Optimizer_hint_tokenizer9get_tokenEPK15charset_info_st(m, v12+int32(36), l1)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L3
	} else {
		goto L29
	}
L29:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4))) = v111
	v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8))) = v113
	v115 = F__ZN16Parser_templates4AND2I21Optimizer_hint_parserNS1_10Table_nameENS1_11Opt_qb_nameEEC2EPS1_(m, v21, l1)
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L3
	} else {
		goto L30
	}
L30:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	if v117 != 0 {
		goto L6
	} else {
		goto L31
	}
L31:
	;
	goto L7
L32:
	;
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 1))))
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 33, 1))))
	v144 = (v130 | v131) & int32(1)
	goto L1
L33:
	;
	goto L34
L34:
	;
	v135 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 1))) = uint8(v135)
	v144 = v135
	goto L1
}
func F__ZN16Parser_templates4OR4CI6ParserNS_13OR_CONTAINER2IS1_NS1_26Currency_with_postfix_signENS1_17Unsigned_currencyENS1_12Postfix_signEEENS_11TokenParserIS1_LN9Tokenizer7TokenIDE264EEENS_4AND2IS1_NS7_IS1_LS9_262EEENS_4OR3CIS1_NS2_IS1_NS1_32Currency0_tail_with_postfix_signENS1_16Approximate_tailES5_EESA_NSB_IS1_NS_4OR2CIS1_NS2_IS1_SF_NS1_12Decimal_tailENS1_4EEEEEEENSB_IS1_NSH_IS1_NS2_IS1_SI_NS1_7IntegerENS1_8FractionEEENSB_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsESL_EENS1_15Integer_elementELS9_0ELm1EEENS_3OPTIS1_NSH_IS1_NS_13OR_CONTAINER3IS1_SM_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENSM_34pDVCLU_signature_Opt_Fraction_bodyENSM_24pDV_Opt_Postfix_currencyEEEEEEES12_EENSU_IS1_NS7_IS1_LS9_265EEEEEEES17_EENSU_IS1_NS_11TokenChoiceIS1_NS_16TokenChoiceCond3IS1_LS9_83ELS9_256ELS9_258EEEEEEEEES1E_EEEENSB_IS1_NS0_IS1_NSV_IS1_S4_NS1_15Prefix_currencyENS1_21Currency_prefix_flagsENS1_11ApproximateEEENSB_IS1_NS7_IS1_LS9_263EEENSU_IS1_S19_EEEENSB_IS1_NSO_IS1_NSP_IS1_NS1_12LS_containerES1J_EENS1A_IS1_NS_16TokenChoiceCond2IS1_LS9_66ELS9_36EEEEELS9_0ELm1EEENSU_IS1_NSH_IS1_NSP_IS1_SF_S1K_EENSB_IS1_NS1_14Zeros_or_ninesES1N_EES12_EEEEEENSB_IS1_NS1A_IS1_NS1I_4CondEEENSU_IS1_NSH_IS1_NS2_IS1_NS1_20LFlagged_approximateES1J_S1K_EENSH_IS1_S1V_NSB_IS1_S1W_NSU_IS1_NSH_IS1_SK_NSB_IS1_NSH_IS1_SN_NSB_IS1_ST_NSU_IS1_NSB_IS1_NS1_22Fraction_pDV_signatureENSO_IS1_NSP_IS1_SQ_SX_EENS1_18Fractional_elementELS9_0ELm0EEEEEEEEENSM_3pDVEEES17_EES17_EEEEEES2C_EENSB_IS1_NS7_IS1_LS9_66EEENSU_IS1_S2I_EEEEEEEEEENS_4AND3IS1_S2C_S17_NSU_IS1_NS1A_IS1_NSY_4CondEEEEEEEEES1E_EENS1_31Postfix_specific_sign_signatureEEC2EPS1_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int64
	_ = v5
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int64
	_ = v30
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int64
	_ = v40
	var v42 int64
	_ = v42
	var v43 int32
	_ = v43
	var v44 int64
	_ = v44
	var v47, v47__h uint64
	_, _ = v47, v47__h
	var v50 int32
	_ = v50
	var v63 int64
	_ = v63
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v91 int32
	_ = v91
	var v93 int64
	_ = v93
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int64
	_ = v102
	var v104 int32
	_ = v104
	var v106 int64
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v118 int64
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v129 int64
	_ = v129
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int64
	_ = v137
	var v139 int64
	_ = v139
	var v140 int32
	_ = v140
	var v141 int64
	_ = v141
	var v143, v143__h uint64
	_, _ = v143, v143__h
	var v146 int32
	_ = v146
	var v157 int64
	_ = v157
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v229 int64
	_ = v229
	var v231 int32
	_ = v231
	var v237 int32
	_ = v237
	var v248 int32
	_ = v248
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v304 int64
	_ = v304
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v359 int64
	_ = v359
	var v360 int32
	_ = v360
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v367 int64
	_ = v367
	var v370 int64
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v379 int32
	_ = v379
	var v383 int32
	_ = v383
	var v384 int64
	_ = v384
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v390 int64
	_ = v390
	var v392, v392__h uint64
	_, _ = v392, v392__h
	var v393 int32
	_ = v393
	var v403 int64
	_ = v403
	var v426 int32
	_ = v426
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v451 int32
	_ = v451
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v484 int64
	_ = v484
	var v486 int64
	_ = v486
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v507 int64
	_ = v507
	var v510 int32
	_ = v510
	var v514 int32
	_ = v514
	var v517 int32
	_ = v517
	var v520 int64
	_ = v520
	var v521 int64
	_ = v521
	var v530 int64
	_ = v530
	var v533 int64
	_ = v533
	var v536, v536__h uint64
	_, _ = v536, v536__h
	var v540, v540__h uint64
	_, _ = v540, v540__h
	var v543 int32
	_ = v543
	var v546 int64
	_ = v546
	var v551 int64
	_ = v551
	var v552 int64
	_ = v552
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v569 int32
	_ = v569
	var v572 int32
	_ = v572
	var v575 int32
	_ = v575
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v591 int32
	_ = v591
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v605 int32
	_ = v605
	var v608 int32
	_ = v608
	var v611 int32
	_ = v611
	var v614 int32
	_ = v614
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v622 int32
	_ = v622
	var v625 int32
	_ = v625
	var v628 int32
	_ = v628
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v636 int32
	_ = v636
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v655 int32
	_ = v655
	var v656 int32
	_ = v656
	var v658 int64
	_ = v658
	var v660 int32
	_ = v660
	var v666 int32
	_ = v666
	var v679 int32
	_ = v679
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v694 int32
	_ = v694
	var v697 int32
	_ = v697
	var v700 int32
	_ = v700
	var v703 int32
	_ = v703
	var v706 int32
	_ = v706
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
	var v714 int32
	_ = v714
	var v717 int32
	_ = v717
	var v720 int32
	_ = v720
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v725 int32
	_ = v725
	var v728 int32
	_ = v728
	var v731 int32
	_ = v731
	var v739 int64
	_ = v739
	var v743 int32
	_ = v743
	var v746 int32
	_ = v746
	var v749 int32
	_ = v749
	var v752 int32
	_ = v752
	var v755 int32
	_ = v755
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v763 int32
	_ = v763
	var v766 int32
	_ = v766
	var v769 int32
	_ = v769
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v777 int32
	_ = v777
	var v785 int32
	_ = v785
	var v787 int32
	_ = v787
	var v788 int64
	_ = v788
	var v789 int32
	_ = v789
	var v790 int32
	_ = v790
	var v795 int64
	_ = v795
	var v796 int32
	_ = v796
	var v800 int32
	_ = v800
	var v801 int32
	_ = v801
	var v803 int64
	_ = v803
	var v805 int64
	_ = v805
	var v806, v806__h uint64
	_, _ = v806, v806__h
	var v807 int32
	_ = v807
	var v818 int64
	_ = v818
	v3 = int32(0)
	v5 = int64(0)
	v20 = m.G0
	v22 = v20 - int32(224)
	m.G0 = v22
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v24 != int32(264) {
		v42 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v43 = int32(16784352)
	v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784352, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v44
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v42
	v47, v47__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(24), v47, v47__h)
	v50 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v50
	base.Simd_p_v128_store(m, l0, int32(60), v47, v47__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v50
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v44
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v44
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 8))) = v44
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = v44
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8))) = v44
	v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784352, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = v63
	if base.I32_wrap_i64(v44) == v50 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v27&int32(1) != 0 {
		v42 = v5
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	F__ZN9Tokenizer9get_tokenEPK15charset_info_st(m, v22+int32(4), l1)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v38
	v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v40
	v42 = v30
	goto L1
L6:
	;
	m.G0 = v22 + int32(224)
	return l0
L7:
	;
	v73 = int32(112)
	v74 = v22 + v73
	v75 = m.G0
	v77 = v75 - v73
	m.G0 = v77
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v79 == int32(262) {
		goto L13
	} else {
		goto L14
	}
L8:
	;
	if v42&int64(4294967295) == int64(0) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	if base.I32_wrap_i64(v63) != 0 {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	goto L7
L11:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4))) = v104
	v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 96, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 8))) = v106
	v109 = v22 + int32(124)
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
	if v110 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L12:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 104, 4))) = v91
	v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 96, 8))) = v93
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	F__ZN9Tokenizer9get_tokenEPK15charset_info_st(m, v77+int32(8), l1)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L4
	} else {
		goto L17
	}
L13:
	;
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v82&int32(1) == int32(0) {
		goto L12
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 104, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 96, 8))) = int64(0)
	goto L11
L16:
	;
	goto L15
L17:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v100
	v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v102
	goto L11
L18:
	;
	m.G0 = v77 + int32(112)
	v484 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 8)))
	v486 = int64(base.Ui64(v484) >> (uint(int64(32)) % 64))
	v487 = base.I32_wrap_i64(v486)
	v488 = base.I32_wrap_i64(v484)
	if v486 == int64(0) {
		goto L145
	} else {
		goto L146
	}
L19:
	;
	base.MemoryFill(m, v109, int32(0), int32(88))
	goto L18
L20:
	;
	goto L21
L21:
	;
	v117 = v77 + int32(8)
	v118 = int64(0)
	v119 = m.G0
	v121 = v119 - int32(112)
	m.G0 = v121
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v123 != int32(264) {
		v139 = v118
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v140 = int32(16784352)
	v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784352, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 8))) = v139
	v143, v143__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v117, int32(8), v143, v143__h)
	v146 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 24, 4))) = v146
	base.Simd_p_v128_store(m, v117, int32(44), v143, v143__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 60, 4))) = v146
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 36, 8))) = v141
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 28, 8))) = v141
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 64, 8))) = v141
	v157 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784352, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 80, 8))) = v157
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 72, 8))) = v157
	if base.I32_wrap_i64(v139) == v146 {
		goto L27
	} else {
		goto L28
	}
L23:
	;
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v126&int32(1) != 0 {
		v139 = v118
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	F__ZN9Tokenizer9get_tokenEPK15charset_info_st(m, v121+int32(8), l1)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L4
	} else {
		goto L25
	}
L25:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v135
	v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v137
	v139 = v129
	goto L22
L26:
	;
	m.G0 = v121 + int32(112)
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
	base.MemoryCopy(m, v109, v117, int32(88))
	if v426 == int32(0) {
		goto L18
	} else {
		goto L125
	}
L27:
	;
	v171 = m.G0
	v173 = v171 - int32(16)
	m.G0 = v173
	v177 = F__ZN16Parser_templates4OR2CI6ParserNS_13OR_CONTAINER2IS1_NS1_16Approximate_tailENS1_12Decimal_tailENS1_4EEEEEEENS_4AND2IS1_NS0_IS1_NS2_IS1_S4_NS1_7IntegerENS1_8FractionEEENS7_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsES8_EENS1_15Integer_elementELN9Tokenizer7TokenIDE0ELm1EEENS_3OPTIS1_NS0_IS1_NS_13OR_CONTAINER3IS1_S9_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENS9_34pDVCLU_signature_Opt_Fraction_bodyENS9_24pDV_Opt_Postfix_currencyEEEEEEESR_EENSJ_IS1_NS_11TokenParserIS1_LSH_265EEEEEEESX_EC2EPS1_(m, v121+int32(8), l1)
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L4
	} else {
		goto L34
	}
L28:
	;
	if v141&int64(4294967295) == int64(0) {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	if v157&int64(4294967295) != int64(0) {
		goto L26
	} else {
		goto L30
	}
L30:
	;
	goto L27
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 88, 4))) = v260
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 84, 4))) = v259
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 80, 4))) = v258
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
	if v265 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L32:
	;
	v258 = v253
	v259 = v254
	v260 = int32(0)
	goto L31
L33:
	;
	v253 = v248
	v254 = int32(0)
	goto L32
L34:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
	if v179 == int32(0) {
		v248 = v3
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 8, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v182) {
		v248 = v3
		goto L33
	} else {
		goto L36
	}
L36:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 12, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v185) {
		v248 = v3
		goto L33
	} else {
		goto L37
	}
L37:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 16, 4)))
	if v188 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 20, 4)))
	if v189 != 0 {
		v248 = v3
		goto L33
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 28, 4)))
	if v190 == int32(0) {
		v248 = v3
		goto L33
	} else {
		goto L42
	}
L41:
	;
	goto L40
L42:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 36, 4)))
	if v193 == int32(0) {
		v248 = v3
		goto L33
	} else {
		goto L43
	}
L43:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 44, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v196) {
		v248 = v3
		goto L33
	} else {
		goto L44
	}
L44:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 48, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v199) {
		v248 = v3
		goto L33
	} else {
		goto L45
	}
L45:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 52, 4)))
	if v202 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 56, 4)))
	if v203 != 0 {
		v248 = v3
		goto L33
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 64, 4)))
	if v204 == int32(0) {
		v248 = v3
		goto L33
	} else {
		goto L50
	}
L49:
	;
	goto L48
L50:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 72, 4)))
	if v207 == int32(0) {
		v258 = v3
		v259 = v3
		v260 = v3
		goto L31
	} else {
		goto L51
	}
L51:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v212 != 0 {
		goto L58
	} else {
		goto L59
	}
L52:
	;
	v248 = int32(0)
	goto L33
L53:
	;
	if v231&int32(1) == int32(0) {
		v258 = v221
		v259 = v220
		v260 = v211
		goto L31
	} else {
		goto L66
	}
L54:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v258 = v237
	v259 = int32(0)
	v260 = int32(1)
	goto L31
L55:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	F__ZN9Tokenizer9get_tokenEPK15charset_info_st(m, v173+int32(4), l1)
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L4
	} else {
		goto L63
	}
L56:
	;
	if v212 == int32(0) {
		goto L54
	} else {
		goto L62
	}
L57:
	;
	if v213 == int32(83) {
		goto L55
	} else {
		goto L61
	}
L58:
	;
	v213 = int32(0)
	goto L60
L59:
	;
	v213 = v211
	goto L60
L60:
	;
	switch v213 - int32(256) {
	case 0, 2:
		goto L55
	case 1:
		goto L56
	default:
		goto L57
	}
L61:
	;
	goto L56
L62:
	;
	goto L52
L63:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v227
	v229 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 4, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v229
	v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v211 != 0 {
		goto L53
	} else {
		goto L64
	}
L64:
	;
	if v231&int32(1) != 0 {
		v253 = v221
		v254 = v220
		goto L32
	} else {
		goto L65
	}
L65:
	;
	goto L54
L66:
	;
	goto L52
L67:
	;
	m.G0 = v173 + int32(16)
	v304 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 80, 8)))
	base.MemoryCopy(m, v117, v177, int32(80))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 80, 8))) = v304
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	if v308 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L68:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 8, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v268) {
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 12, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v271) {
		goto L67
	} else {
		goto L70
	}
L70:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 16, 4)))
	if v274 != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 20, 4)))
	if v275 != 0 {
		goto L67
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 28, 4)))
	if v276 == int32(0) {
		goto L67
	} else {
		goto L75
	}
L74:
	;
	goto L73
L75:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 36, 4)))
	if v279 == int32(0) {
		goto L67
	} else {
		goto L76
	}
L76:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 44, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v282) {
		goto L67
	} else {
		goto L77
	}
L77:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 48, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v285) {
		goto L67
	} else {
		goto L78
	}
L78:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 52, 4)))
	if v288 != 0 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 56, 4)))
	if v289 != 0 {
		goto L67
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 64, 4)))
	if v290 == int32(0) {
		goto L67
	} else {
		goto L83
	}
L82:
	;
	goto L81
L83:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 72, 4)))
	if v293 == int32(0) {
		goto L67
	} else {
		goto L84
	}
L84:
	;
	if v260 != 0 {
		goto L67
	} else {
		goto L85
	}
L85:
	;
	v296 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v296)
	base.MemoryFill(m, v177, int32(0), int32(80))
	goto L67
L86:
	;
	v344 = v77 + int32(52)
	v346 = v77 + int32(16)
	v347 = int32(0)
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v350 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v350 != 0 {
		goto L111
	} else {
		goto L112
	}
L87:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v311) {
		goto L86
	} else {
		goto L88
	}
L88:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 12, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v314) {
		goto L86
	} else {
		goto L89
	}
L89:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 16, 4)))
	if v317 != 0 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 20, 4)))
	if v318 != 0 {
		goto L86
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 28, 4)))
	if v319 == int32(0) {
		goto L86
	} else {
		goto L94
	}
L93:
	;
	goto L92
L94:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 36, 4)))
	if v322 == int32(0) {
		goto L86
	} else {
		goto L95
	}
L95:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 44, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v325) {
		goto L86
	} else {
		goto L96
	}
L96:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 48, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v328) {
		goto L86
	} else {
		goto L97
	}
L97:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 52, 4)))
	if v331 != 0 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 56, 4)))
	if v332 != 0 {
		goto L86
	} else {
		goto L101
	}
L99:
	;
	goto L100
L100:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 64, 4)))
	if v333 == int32(0) {
		goto L86
	} else {
		goto L102
	}
L101:
	;
	goto L100
L102:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 72, 4)))
	if v336 == int32(0) {
		goto L86
	} else {
		goto L103
	}
L103:
	;
	if v304&int64(4294967295) != int64(0) {
		goto L26
	} else {
		goto L104
	}
L104:
	;
	goto L86
L105:
	;
	v392, v392__h = 0x0, 0x0
	v393 = int32(0)
	base.Simd_p_v128_store(m, v346, v393, v392, v392__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 16, 4))) = v393
	base.Simd_p_v128_store(m, v344, v393, v392, v392__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 16, 4))) = v393
	v403 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784352, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 8))) = v403
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 36, 8))) = v403
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 28, 8))) = v403
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 72, 8))) = v403
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 64, 8))) = v403
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 80, 8))) = base.I64_extend_i32_u(v387) | v390<<(uint(int64(32))%64)
	goto L26
L106:
	;
	v383 = v372 & int32(1)
	if v383 != 0 {
		goto L119
	} else {
		goto L120
	}
L107:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v387 = v379
	v390 = int64(0)
	goto L105
L108:
	;
	v359 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	F__ZN9Tokenizer9get_tokenEPK15charset_info_st(m, v121+int32(100), l1)
	mBase = m.M
	v364 = m.ExcPending
	if v364 != 0 {
		goto L4
	} else {
		goto L116
	}
L109:
	;
	if v350 == int32(0) {
		goto L107
	} else {
		goto L115
	}
L110:
	;
	if v351 == int32(83) {
		goto L108
	} else {
		goto L114
	}
L111:
	;
	v351 = v347
	goto L113
L112:
	;
	v351 = v349
	goto L113
L113:
	;
	switch v351 - int32(256) {
	case 0, 2:
		goto L108
	case 1:
		goto L109
	default:
		goto L110
	}
L114:
	;
	goto L109
L115:
	;
	v387 = v347
	v390 = int64(0)
	goto L105
L116:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v365
	v367 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 100, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v367
	v370 = int64(base.Ui64(v359) >> (uint(int64(32)) % 64))
	v371 = base.I32_wrap_i64(v359)
	v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v349 != 0 {
		goto L106
	} else {
		goto L117
	}
L117:
	;
	if v372&int32(1) != 0 {
		v387 = v371
		v390 = v370
		goto L105
	} else {
		goto L118
	}
L118:
	;
	goto L107
L119:
	;
	v384 = int64(0)
	goto L121
L120:
	;
	v384 = v370
	goto L121
L121:
	;
	if v383 != 0 {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v386 = int32(0)
	goto L124
L123:
	;
	v386 = v371
	goto L124
L124:
	;
	v387 = v386
	v390 = v384
	goto L105
L125:
	;
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	if v431 == int32(0) {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v463 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v463)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 8))) = int64(0)
	goto L18
L127:
	;
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 20, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v434) {
		goto L126
	} else {
		goto L128
	}
L128:
	;
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 24, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v437) {
		goto L126
	} else {
		goto L129
	}
L129:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 28, 4)))
	if v440 != 0 {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 32, 4)))
	if v441 != 0 {
		goto L126
	} else {
		goto L133
	}
L131:
	;
	goto L132
L132:
	;
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 40, 4)))
	if v442 == int32(0) {
		goto L126
	} else {
		goto L134
	}
L133:
	;
	goto L132
L134:
	;
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 48, 4)))
	if v445 == int32(0) {
		goto L126
	} else {
		goto L135
	}
L135:
	;
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 56, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v448) {
		goto L126
	} else {
		goto L136
	}
L136:
	;
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 60, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v451) {
		goto L126
	} else {
		goto L137
	}
L137:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 64, 4)))
	if v454 != 0 {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 68, 4)))
	if v455 != 0 {
		goto L126
	} else {
		goto L141
	}
L139:
	;
	goto L140
L140:
	;
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 76, 4)))
	if v456 == int32(0) {
		goto L126
	} else {
		goto L142
	}
L141:
	;
	goto L140
L142:
	;
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 84, 4)))
	if v459 == int32(0) {
		goto L126
	} else {
		goto L143
	}
L143:
	;
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 92, 4)))
	if v462 != 0 {
		goto L18
	} else {
		goto L144
	}
L144:
	;
	goto L126
L145:
	;
	v497 = int32(0)
	goto L147
L146:
	;
	v493 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 1))))
	if v493 == int32(48) {
		goto L148
	} else {
		goto L149
	}
L147:
	;
	v499 = l0 + int32(44)
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 36, 4)))
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 32, 4)))
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 28, 4)))
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 24, 4)))
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 20, 4)))
	if v488 == int32(0) {
		goto L152
	} else {
		goto L153
	}
L148:
	;
	v496 = v487
	goto L150
L149:
	;
	v496 = int32(0)
	goto L150
L150:
	;
	v497 = v496
	goto L147
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v501
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v502
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v503
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v504
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v497 + v500
	v530 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784352, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v530
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v530
	v533 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 0, 8))) = v533
	base.Simd_p_fx130(m, v74, v499)
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 40, 4))) = v543
	v546 = v521 & int64(4294967295)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v546 | v520<<(uint(int64(32))%64)
	v551 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 84, 8)))
	v552 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 92, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = v552
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = v551
	if base.I32_wrap_i64(v530) == int32(0) {
		goto L159
	} else {
		goto L160
	}
L152:
	;
	v507 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 12, 8)))
	v520 = int64(base.Ui64(v507) >> (uint(int64(32)) % 64))
	v521 = v507
	goto L151
L153:
	;
	goto L154
L154:
	;
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 4)))
	if v510 == int32(0) {
		v520 = v486
		v521 = v484
		goto L151
	} else {
		goto L155
	}
L155:
	;
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 12, 4)))
	if v514 == v488+v487 {
		goto L156
	} else {
		goto L157
	}
L156:
	;
	v517 = v510
	goto L158
L157:
	;
	v517 = int32(0)
	goto L158
L158:
	;
	v520 = base.I64_extend_i32_u(v517 + v487)
	v521 = v484
	goto L151
L159:
	;
	v591 = int32(0)
	v594 = m.G0
	v596 = v594 - int32(16)
	m.G0 = v596
	v600 = F__ZN16Parser_templates4OR4CI6ParserNS_13OR_CONTAINER3IS1_NS1_17Unsigned_currencyENS1_15Prefix_currencyENS1_21Currency_prefix_flagsENS1_11ApproximateEEENS_4AND2IS1_NS_11TokenParserIS1_LN9Tokenizer7TokenIDE263EEENS_3OPTIS1_NS_4OR2CIS1_NS_13OR_CONTAINER2IS1_NS1_16Approximate_tailENS1_12Decimal_tailENS1_4EEEEEEENS8_IS1_NSE_IS1_NSF_IS1_SH_NS1_7IntegerENS1_8FractionEEENS8_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsESK_EENS1_15Integer_elementELSB_0ELm1EEENSD_IS1_NSE_IS1_NS2_IS1_SL_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENSL_34pDVCLU_signature_Opt_Fraction_bodyENSL_24pDV_Opt_Postfix_currencyEEEEEEESZ_EENSD_IS1_NS9_IS1_LSB_265EEEEEEES14_EEEEEENS8_IS1_NSN_IS1_NSO_IS1_NS1_12LS_containerES5_EENS_11TokenChoiceIS1_NS_16TokenChoiceCond2IS1_LSB_66ELSB_36EEEEELSB_0ELm1EEENSD_IS1_NSE_IS1_NSO_IS1_SG_S6_EENS8_IS1_NS1_14Zeros_or_ninesES17_EESZ_EEEEEENS8_IS1_NS1B_IS1_NS4_4CondEEENSD_IS1_NSE_IS1_NSF_IS1_NS1_20LFlagged_approximateES5_S6_EENSE_IS1_S1G_NS8_IS1_S1H_NSD_IS1_NSE_IS1_SJ_NS8_IS1_NSE_IS1_SM_NS8_IS1_SS_NSD_IS1_NS8_IS1_NS1_22Fraction_pDV_signatureENSN_IS1_NSO_IS1_SP_SU_EENS1_18Fractional_elementELSB_0ELm0EEEEEEEEENSL_3pDVEEES14_EES14_EEEEEES1X_EENS8_IS1_NS9_IS1_LSB_66EEENSD_IS1_S23_EEEEEEEEEENS_4AND3IS1_S1X_S14_NSD_IS1_NS1B_IS1_NSV_4CondEEEEEEEEC2EPS1_(m, v22+int32(4), l1)
	mBase = m.M
	v601 = m.ExcPending
	if v601 != 0 {
		goto L4
	} else {
		goto L182
	}
L160:
	;
	if v546 == int64(0) {
		goto L159
	} else {
		goto L161
	}
L161:
	;
	if base.Ui32(int32(1)) < base.Ui32(v504) {
		goto L159
	} else {
		goto L162
	}
L162:
	;
	if base.Ui32(int32(1)) < base.Ui32(v503) {
		goto L159
	} else {
		goto L163
	}
L163:
	;
	if v501 != 0 {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v565 = v502
	goto L166
L165:
	;
	v565 = int32(0)
	goto L166
L166:
	;
	if v565 != 0 {
		goto L159
	} else {
		goto L167
	}
L167:
	;
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v566 == int32(0) {
		goto L159
	} else {
		goto L168
	}
L168:
	;
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v569 == int32(0) {
		goto L159
	} else {
		goto L169
	}
L169:
	;
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v572) {
		goto L159
	} else {
		goto L170
	}
L170:
	;
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v575) {
		goto L159
	} else {
		goto L171
	}
L171:
	;
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v578 != 0 {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v579 != 0 {
		goto L159
	} else {
		goto L175
	}
L173:
	;
	goto L174
L174:
	;
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v580 == int32(0) {
		goto L159
	} else {
		goto L176
	}
L175:
	;
	goto L174
L176:
	;
	if v551&int64(4294967295) == int64(0) {
		goto L159
	} else {
		goto L177
	}
L177:
	;
	if v552&int64(4294967295) != int64(0) {
		goto L6
	} else {
		goto L178
	}
L178:
	;
	goto L159
L179:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 104, 4))) = v688
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 100, 4))) = v690
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 96, 4))) = v689
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 0, 4)))
	if v694 == int32(0) {
		goto L217
	} else {
		goto L218
	}
L180:
	;
	v688 = int32(0)
	v689 = v684
	v690 = v685
	goto L179
L181:
	;
	v684 = v679
	v685 = int32(0)
	goto L180
L182:
	;
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 0, 4)))
	if v602 == int32(0) {
		v679 = v591
		goto L181
	} else {
		goto L183
	}
L183:
	;
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 8, 4)))
	if v605 == int32(0) {
		v679 = v591
		goto L181
	} else {
		goto L184
	}
L184:
	;
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 16, 4)))
	if v608 == int32(0) {
		v679 = v591
		goto L181
	} else {
		goto L185
	}
L185:
	;
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 24, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v611) {
		v679 = v591
		goto L181
	} else {
		goto L186
	}
L186:
	;
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 28, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v614) {
		v679 = v591
		goto L181
	} else {
		goto L187
	}
L187:
	;
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 32, 4)))
	if v617 != 0 {
		goto L188
	} else {
		goto L189
	}
L188:
	;
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 36, 4)))
	if v618 != 0 {
		v679 = v591
		goto L181
	} else {
		goto L191
	}
L189:
	;
	goto L190
L190:
	;
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 44, 4)))
	if v619 == int32(0) {
		v679 = v591
		goto L181
	} else {
		goto L192
	}
L191:
	;
	goto L190
L192:
	;
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 52, 4)))
	if v622 == int32(0) {
		v679 = v591
		goto L181
	} else {
		goto L193
	}
L193:
	;
	v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 60, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v625) {
		v679 = v591
		goto L181
	} else {
		goto L194
	}
L194:
	;
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 64, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v628) {
		v679 = v591
		goto L181
	} else {
		goto L195
	}
L195:
	;
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 68, 4)))
	if v631 != 0 {
		goto L196
	} else {
		goto L197
	}
L196:
	;
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 72, 4)))
	if v632 != 0 {
		v679 = v591
		goto L181
	} else {
		goto L199
	}
L197:
	;
	goto L198
L198:
	;
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 80, 4)))
	if v633 == int32(0) {
		v679 = v591
		goto L181
	} else {
		goto L200
	}
L199:
	;
	goto L198
L200:
	;
	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 88, 4)))
	if v636 == int32(0) {
		v688 = v591
		v689 = v591
		v690 = v591
		goto L179
	} else {
		goto L201
	}
L201:
	;
	v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v641 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v641 != 0 {
		goto L208
	} else {
		goto L209
	}
L202:
	;
	v679 = int32(0)
	goto L181
L203:
	;
	if v660&int32(1) == int32(0) {
		v688 = v640
		v689 = v650
		v690 = v649
		goto L179
	} else {
		goto L216
	}
L204:
	;
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v688 = int32(1)
	v689 = v666
	v690 = int32(0)
	goto L179
L205:
	;
	v649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	F__ZN9Tokenizer9get_tokenEPK15charset_info_st(m, v596+int32(4), l1)
	mBase = m.M
	v655 = m.ExcPending
	if v655 != 0 {
		goto L4
	} else {
		goto L213
	}
L206:
	;
	if v641 == int32(0) {
		goto L204
	} else {
		goto L212
	}
L207:
	;
	if v642 == int32(83) {
		goto L205
	} else {
		goto L211
	}
L208:
	;
	v642 = int32(0)
	goto L210
L209:
	;
	v642 = v640
	goto L210
L210:
	;
	switch v642 - int32(256) {
	case 0, 2:
		goto L205
	case 1:
		goto L206
	default:
		goto L207
	}
L211:
	;
	goto L206
L212:
	;
	goto L202
L213:
	;
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v656
	v658 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 4, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v658
	v660 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v640 != 0 {
		goto L203
	} else {
		goto L214
	}
L214:
	;
	if v660&int32(1) != 0 {
		v684 = v650
		v685 = v649
		goto L180
	} else {
		goto L215
	}
L215:
	;
	goto L204
L216:
	;
	goto L202
L217:
	;
	m.G0 = v596 + int32(16)
	v739 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 96, 8)))
	base.MemoryCopy(m, l0, v600, int32(96))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = v739
	v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v743 == int32(0) {
		goto L238
	} else {
		goto L239
	}
L218:
	;
	v697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 8, 4)))
	if v697 == int32(0) {
		goto L217
	} else {
		goto L219
	}
L219:
	;
	v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 16, 4)))
	if v700 == int32(0) {
		goto L217
	} else {
		goto L220
	}
L220:
	;
	v703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 24, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v703) {
		goto L217
	} else {
		goto L221
	}
L221:
	;
	v706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 28, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v706) {
		goto L217
	} else {
		goto L222
	}
L222:
	;
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 32, 4)))
	if v709 != 0 {
		goto L223
	} else {
		goto L224
	}
L223:
	;
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 36, 4)))
	if v710 != 0 {
		goto L217
	} else {
		goto L226
	}
L224:
	;
	goto L225
L225:
	;
	v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 44, 4)))
	if v711 == int32(0) {
		goto L217
	} else {
		goto L227
	}
L226:
	;
	goto L225
L227:
	;
	v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 52, 4)))
	if v714 == int32(0) {
		goto L217
	} else {
		goto L228
	}
L228:
	;
	v717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 60, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v717) {
		goto L217
	} else {
		goto L229
	}
L229:
	;
	v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 64, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v720) {
		goto L217
	} else {
		goto L230
	}
L230:
	;
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 68, 4)))
	if v723 != 0 {
		goto L231
	} else {
		goto L232
	}
L231:
	;
	v724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 72, 4)))
	if v724 != 0 {
		goto L217
	} else {
		goto L234
	}
L232:
	;
	goto L233
L233:
	;
	v725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 80, 4)))
	if v725 == int32(0) {
		goto L217
	} else {
		goto L235
	}
L234:
	;
	goto L233
L235:
	;
	v728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 88, 4)))
	if v728 == int32(0) {
		goto L217
	} else {
		goto L236
	}
L236:
	;
	if v688 != 0 {
		goto L217
	} else {
		goto L237
	}
L237:
	;
	v731 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v731)
	base.MemoryFill(m, v600, int32(0), int32(96))
	goto L217
L238:
	;
	v785 = l0 + int32(60)
	v787 = l0 + int32(24)
	v788 = int64(0)
	v789 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v789 != 0 {
		v805 = v788
		goto L259
	} else {
		goto L260
	}
L239:
	;
	v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v746 == int32(0) {
		goto L238
	} else {
		goto L240
	}
L240:
	;
	v749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v749 == int32(0) {
		goto L238
	} else {
		goto L241
	}
L241:
	;
	v752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v752) {
		goto L238
	} else {
		goto L242
	}
L242:
	;
	v755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v755) {
		goto L238
	} else {
		goto L243
	}
L243:
	;
	v758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v758 != 0 {
		goto L244
	} else {
		goto L245
	}
L244:
	;
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v759 != 0 {
		goto L238
	} else {
		goto L247
	}
L245:
	;
	goto L246
L246:
	;
	v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v760 == int32(0) {
		goto L238
	} else {
		goto L248
	}
L247:
	;
	goto L246
L248:
	;
	v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v763 == int32(0) {
		goto L238
	} else {
		goto L249
	}
L249:
	;
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v766) {
		goto L238
	} else {
		goto L250
	}
L250:
	;
	v769 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v769) {
		goto L238
	} else {
		goto L251
	}
L251:
	;
	v772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v772 != 0 {
		goto L252
	} else {
		goto L253
	}
L252:
	;
	v773 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v773 != 0 {
		goto L238
	} else {
		goto L255
	}
L253:
	;
	goto L254
L254:
	;
	v774 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v774 == int32(0) {
		goto L238
	} else {
		goto L256
	}
L255:
	;
	goto L254
L256:
	;
	v777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v777 == int32(0) {
		goto L238
	} else {
		goto L257
	}
L257:
	;
	if v739&int64(4294967295) != int64(0) {
		goto L6
	} else {
		goto L258
	}
L258:
	;
	goto L238
L259:
	;
	v806, v806__h = 0x0, 0x0
	v807 = int32(0)
	base.Simd_p_v128_store(m, v787, v807, v806, v806__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v787)), 16, 4))) = v807
	base.Simd_p_v128_store(m, v785, v807, v806, v806__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 16, 4))) = v807
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = v805
	v818 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784352, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v818
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v818
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v818
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v818
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 8))) = v818
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = v818
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8))) = v818
	goto L6
L260:
	;
	v790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v790&int32(-3) != int32(256) {
		v805 = v788
		goto L259
	} else {
		goto L261
	}
L261:
	;
	v795 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	F__ZN9Tokenizer9get_tokenEPK15charset_info_st(m, v22+int32(212), l1)
	mBase = m.M
	v800 = m.ExcPending
	if v800 != 0 {
		goto L4
	} else {
		goto L262
	}
L262:
	;
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 220, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v801
	v803 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 212, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v803
	v805 = v795
	goto L259
}
