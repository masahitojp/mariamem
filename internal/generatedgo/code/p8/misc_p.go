package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_pcmp(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = v4 - v5
	if v6 != 0 {
		v10 = v6
	} else {
		v7 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
		v8 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 2))))
		v10 = v7 - v8
	}
	return v10
}
func F_peek_ignore_err(m *base.Module, l0 int32) int32 {
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	v3 = int32(1)
	switch l0 - int32(308) {
	case 0, 15, 19, 35:
		v11 = v3
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 16, 17, 18, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		v11 = int32(0)
	default:
		if l0 == int32(-6) {
			v11 = v3
		} else {
			if l0 == int32(397) {
				v11 = v3
			} else {
				v11 = int32(0)
			}
		}
	}
	return v11
}
func F_pem_write_data(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int64
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int64
	_ = v95
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	v7 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	v19 = int32(2)
	v22 = base.I32_div_u_s(l3+v19, int32(3))
	v24 = v22 << (uint(v19) % 32)
	v30 = F_strlen(m, l0)
	mBase = m.M
	v31 = int32(1)
	v34 = F_strlen(m, l1)
	mBase = m.M
	if v7 < v34 {
		v40 = v34 + v31
	} else {
		v40 = v7
	}
	v43 = v24 + int32(base.Ui32(v24+int32(60))>>(uint(int32(6))%32)) + v30<<(uint(v31)%32) + v40 + int32(32)
	v44 = F_wolfSSL_Malloc(m, v43)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		return int32(0)
	} else {
		if v44 == int32(0) {
			v120 = int32(-125)
			m.G0 = v17 + int32(16)
			return v120
		} else {
			v51 = int32(8927458)
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8927458, 7, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 7, 4))) = v52
			v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8927458, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 8))) = v54
			v57 = v44 + int32(11)
			v58 = int32(0)
			v59 = base.B2i32(v30 == v58)
			if v59 == v58 {
				base.MemoryCopy(m, v57, l0, v30)
			} else {
			}
			v63 = v57 + v30
			v64 = int32(8950457)
			v66 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8950457, 4, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 2))) = uint16(v66)
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8950457, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = v68
			v71 = v63 + int32(6)
			if int32(0) < v34 {
				if v34 != 0 {
					base.MemoryCopy(m, v71, l1, v34)
				} else {
				}
				v75 = v34 + v71
				v76 = int32(10)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))) = uint8(v76)
				v81 = v75 + int32(1)
			} else {
				v81 = v71
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v44 - v81 + v43
			v88 = F_DoBase64_Encode(m, l2, l3, v81, v17+int32(12), int32(0))
			mBase = m.M
			if v88 == int32(0) {
				v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
				v92 = v81 + v91
				v94 = int32(8927912)
				v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8927912, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 8))) = v95
				v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8927912, 8, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 1))) = uint8(v97)
				v100 = v92 + int32(9)
				if v59 == int32(0) {
					base.MemoryCopy(m, v100, l0, v30)
				} else {
				}
				v104 = v100 + v30
				v105 = int32(8950457)
				v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8950457, 4, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 2))) = uint16(v107)
				v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8950457, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4))) = v109
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v44
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v104 - v44 + int32(6)
				v120 = int32(0)
				m.G0 = v17 + int32(16)
				return v120
			} else {
				F_wolfSSL_Free(m, v44)
				mBase = m.M
				v118 = m.ExcPending
				if v118 != 0 {
					return int32(0)
				} else {
					v120 = v88
					m.G0 = v17 + int32(16)
					return v120
				}
			}
		}
	}
}
func F_processblock_1(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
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
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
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
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v135 int32
	_ = v135
	var v144 int32
	_ = v144
	var v153 int32
	_ = v153
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v176 int32
	_ = v176
	var v185 int32
	_ = v185
	var v194 int32
	_ = v194
	var v203 int32
	_ = v203
	var v216 int32
	_ = v216
	var v225 int32
	_ = v225
	var v234 int32
	_ = v234
	var v243 int32
	_ = v243
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v296 int32
	_ = v296
	var v305 int32
	_ = v305
	var v314 int32
	_ = v314
	var v323 int32
	_ = v323
	var v336 int32
	_ = v336
	var v345 int32
	_ = v345
	var v354 int32
	_ = v354
	var v363 int32
	_ = v363
	var v376 int32
	_ = v376
	var v385 int32
	_ = v385
	var v394 int32
	_ = v394
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v449 int32
	_ = v449
	var v456 int32
	_ = v456
	var v466 int32
	_ = v466
	var v473 int32
	_ = v473
	var v476 int32
	_ = v476
	var v484 int32
	_ = v484
	var v491 int32
	_ = v491
	var v501 int32
	_ = v501
	var v508 int32
	_ = v508
	var v511 int32
	_ = v511
	var v519 int32
	_ = v519
	var v526 int32
	_ = v526
	var v536 int32
	_ = v536
	var v543 int32
	_ = v543
	var v547 int32
	_ = v547
	var v555 int32
	_ = v555
	var v557 int32
	_ = v557
	var v565 int32
	_ = v565
	var v567 int32
	_ = v567
	var v575 int32
	_ = v575
	var v577 int32
	_ = v577
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v601 int32
	_ = v601
	var v611 int32
	_ = v611
	var v621 int32
	_ = v621
	var v631 int32
	_ = v631
	var v645 int32
	_ = v645
	var v655 int32
	_ = v655
	var v665 int32
	_ = v665
	var v675 int32
	_ = v675
	var v686 int32
	_ = v686
	var v699 int32
	_ = v699
	var v712 int32
	_ = v712
	v27 = m.G0
	v29 = v27 + int32(-64)
	v36 = int32(0)
	for {
		v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v36)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v36)), 0, 4))) = v58
		v61 = v36 + int32(4)
		if v61 != int32(64) {
			v36 = v61
			continue
		} else {
			break
		}
		break
	}
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 52, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 20, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 40, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 56, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 48, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 60, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 44, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 28, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 12, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v93 = int32(7)
	v95 = base.I32_rotl(v74+(v85+((v81^v83)&v79^v83))-int32(680876936), v93) + v79
	v102 = int32(12)
	v104 = base.I32_rotl(v65+v83+(v95&(v79^v81)^v81)-int32(389564586), v102) + v95
	v111 = int32(17)
	v113 = base.I32_rotl(v67+v81+(v104&(v95^v79)^v79)+int32(606105819), v111) + v104
	v120 = int32(22)
	v122 = base.I32_rotl(v78+v79+(v113&(v95^v104)^v95)-int32(1044525330), v120) + v113
	v135 = base.I32_rotl(v73+((v104^v113)&v122^v104+v95)-int32(176418897), v93) + v122
	v144 = base.I32_rotl(v104+v66+(v135&(v113^v122)^v113)+int32(1200080426), v102) + v135
	v153 = base.I32_rotl(v113+v68+(v144&(v135^v122)^v122)-int32(1473231341), v111) + v144
	v162 = base.I32_rotl(v77+v122+(v153&(v135^v144)^v135)-int32(45705983), v120) + v153
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 36, 4)))
	v176 = base.I32_rotl(v72+((v144^v153)&v162^v144+v135)+int32(1770035416), v93) + v162
	v185 = base.I32_rotl(v165+v144+(v176&(v153^v162)^v153)-int32(1958414417), v102) + v176
	v194 = base.I32_rotl(v153+v69+(v185&(v176^v162)^v162)-int32(42063), v111) + v185
	v203 = base.I32_rotl(v76+v162+(v194&(v185^v176)^v176)-int32(1990404162), v120) + v194
	v216 = base.I32_rotl(v71+((v185^v194)&v203^v185+v176)+int32(1804603682), v93) + v203
	v225 = base.I32_rotl(v185+v64+(v216&(v194^v203)^v194)-int32(40341101), v102) + v216
	v234 = base.I32_rotl(v194+v70+(v225&(v216^v203)^v203)-int32(1502002290), v111) + v225
	v243 = base.I32_rotl(v75+v203+(v234&(v216^v225)^v216)+int32(1236535329), v120) + v234
	v254 = int32(5)
	v256 = base.I32_rotl(v65+(v225&(v234^v243)^v234+v216)-int32(165796510), v254) + v243
	v263 = int32(9)
	v265 = base.I32_rotl(v225+v68+((v256^v243)&v234^v243)-int32(1069501632), v263) + v256
	v272 = int32(14)
	v274 = base.I32_rotl(v234+v76+((v265^v256)&v243^v256)+int32(643717713), v272) + v265
	v281 = int32(20)
	v283 = base.I32_rotl(v74+v243+((v274^v265)&v256^v265)-int32(373897302), v281) + v274
	v296 = base.I32_rotl(v66+(v265&(v274^v283)^v274+v256)-int32(701558691), v254) + v283
	v305 = base.I32_rotl(v265+v69+((v296^v283)&v274^v283)+int32(38016083), v263) + v296
	v314 = base.I32_rotl(v274+v75+((v305^v296)&v283^v296)-int32(660478335), v272) + v305
	v323 = base.I32_rotl(v73+v283+((v314^v305)&v296^v305)-int32(405537848), v281) + v314
	v336 = base.I32_rotl(v305&(v314^v323)^v314+v296+v165+int32(568446438), v254) + v323
	v345 = base.I32_rotl(v305+v70+((v336^v323)&v314^v323)-int32(1019803690), v263) + v336
	v354 = base.I32_rotl(v314+v78+((v345^v336)&v323^v336)-int32(187363961), v272) + v345
	v363 = base.I32_rotl(v72+v323+((v354^v345)&v336^v345)+int32(1163531501), v281) + v354
	v376 = base.I32_rotl(v64+(v345&(v354^v363)^v354+v336)-int32(1444681467), v254) + v363
	v385 = base.I32_rotl(v345+v67+((v376^v363)&v354^v363)-int32(51403784), v263) + v376
	v394 = base.I32_rotl(v354+v77+((v385^v376)&v363^v376)+int32(1735328473), v272) + v385
	v403 = base.I32_rotl(v71+v363+((v394^v385)&v376^v385)-int32(1926607734), v281) + v394
	v406 = v394 ^ v403
	v412 = int32(4)
	v414 = base.I32_rotl(v66+(v385^v406+v376)-int32(378558), v412) + v403
	v419 = int32(11)
	v421 = base.I32_rotl(v385+v72+(v406^v414)-int32(2022574463), v419) + v414
	v429 = int32(16)
	v431 = base.I32_rotl(v394+v76+(v414^v403^v421)+int32(1839030562), v429) + v421
	v436 = int32(23)
	v438 = base.I32_rotl(v70+v403+(v421^v414^v431)-int32(35309556), v436) + v431
	v441 = v431 ^ v438
	v449 = base.I32_rotl(v65+(v421^v441+v414)-int32(1530992060), v412) + v438
	v456 = base.I32_rotl(v421+v73+(v441^v449)+int32(1272893353), v419) + v449
	v466 = base.I32_rotl(v431+v77+(v449^v438^v456)-int32(155497632), v429) + v456
	v473 = base.I32_rotl(v69+v438+(v456^v449^v466)-int32(1094730640), v436) + v466
	v476 = v466 ^ v473
	v484 = base.I32_rotl(v64+(v456^v476+v449)+int32(681279174), v412) + v473
	v491 = base.I32_rotl(v456+v74+(v476^v484)-int32(358537222), v419) + v484
	v501 = base.I32_rotl(v466+v78+(v484^v473^v491)-int32(722521979), v429) + v491
	v508 = base.I32_rotl(v68+v473+(v491^v484^v501)+int32(76029189), v436) + v501
	v511 = v501 ^ v508
	v519 = base.I32_rotl(v491^v511+v484+v165-int32(640364487), v412) + v508
	v526 = base.I32_rotl(v491+v71+(v511^v519)-int32(421815835), v419) + v519
	v536 = base.I32_rotl(v501+v75+(v519^v508^v526)+int32(530742520), v429) + v526
	v543 = base.I32_rotl(v67+v508+(v526^v519^v536)-int32(995338651), v436) + v536
	v547 = int32(-1)
	v555 = int32(6)
	v557 = base.I32_rotl(v543|(v526^v547)^v536+v519+v74-int32(198630844), v555) + v543
	v565 = int32(10)
	v567 = base.I32_rotl(v526+v77+(v557|(v536^v547)^v543)+int32(1126891415), v565) + v557
	v575 = int32(15)
	v577 = base.I32_rotl(v536+v70+(v567|(v543^v547)^v557)-int32(1416354905), v575) + v567
	v585 = int32(21)
	v587 = base.I32_rotl(v66+v543+(v577|(v557^v547)^v567)-int32(57434055), v585) + v577
	v601 = base.I32_rotl(v587|(v567^v547)^v577+v557+v71+int32(1700485571), v555) + v587
	v611 = base.I32_rotl(v567+v78+(v601|(v577^v547)^v587)-int32(1894986606), v565) + v601
	v621 = base.I32_rotl(v577+v69+(v611|(v587^v547)^v601)-int32(1051523), v575) + v611
	v631 = base.I32_rotl(v65+v587+(v621|(v601^v547)^v611)-int32(2054922799), v585) + v621
	v645 = base.I32_rotl(v631|(v611^v547)^v621+v601+v72+int32(1873313359), v555) + v631
	v655 = base.I32_rotl(v611+v75+(v645|(v621^v547)^v631)-int32(30611744), v565) + v645
	v665 = base.I32_rotl(v621+v68+(v655|(v631^v547)^v645)-int32(1560198380), v575) + v655
	v675 = base.I32_rotl(v64+v631+(v665|(v645^v547)^v655)+int32(1309151649), v585) + v665
	v686 = base.I32_rotl(v675|(v655^v547)^v665+v645+v73-int32(145523070), v555) + v675
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v686 + v85
	v699 = base.I32_rotl(v655+v76+(v686|(v665^v547)^v675)-int32(1120210379), v565) + v686
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v83 + v699
	v712 = base.I32_rotl(v665+v67+(v699|(v675^v547)^v686)+int32(718787259), v575) + v699
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v81 + v712
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v79 + (base.I32_rotl(v675+v165+(v712|(v686^v547)^v699)-int32(343485551), v585) + v712)
	return
}
