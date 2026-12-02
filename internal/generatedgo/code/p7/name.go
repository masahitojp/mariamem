package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_SetNameEx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	v5 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v5
	v20 = F_SetNameRdnItems(m, v5, v5, v5, l2)
	mBase = m.M
	if v20 <= v5 {
		v86 = v5
		m.G0 = v12 + int32(16)
		return v86
	} else {
		v24 = int32(0)
		if v24 < v20 {
			v27 = v20
		} else {
			v27 = v24
		}
		v29 = v27 * int32(20)
		v30 = F_wolfSSL_Malloc(m, v29)
		mBase = m.M
		v33 = m.ExcPending
		if v33 != 0 {
			return int32(0)
		} else {
			if v30 == int32(0) {
				v61 = int32(0)
				v63 = v61
				v64 = int32(-125)
				v65 = v61
				if base.Ui32(l1) < base.Ui32(v63) {
					v70 = int32(-132)
				} else {
					v70 = int32(0)
				}
				if v64 != 0 {
					v71 = v64
				} else {
					v71 = v70
				}
				if l0 != 0 {
					v72 = v71
				} else {
					v72 = v64
				}
				if v72 != 0 {
					v73 = v72
				} else {
					v73 = v63
				}
				if l0 == int32(0) {
					v77 = v73
				} else {
					if v72 != 0 {
						v77 = v73
					} else {
						v76 = F_SetASN_Items(m, v65, v30, v27, l0)
						mBase = m.M
						v77 = v76
					}
				}
				if v65 != 0 {
					F_wolfSSL_Free(m, v65)
					mBase = m.M
					v79 = m.ExcPending
					if v79 != 0 {
						return int32(0)
					} else {
						if v30 == int32(0) {
							v86 = v77
							m.G0 = v12 + int32(16)
							return v86
						} else {
							F_wolfSSL_Free(m, v30)
							mBase = m.M
							v83 = m.ExcPending
							if v83 != 0 {
								return int32(0)
							} else {
								v86 = v77
								m.G0 = v12 + int32(16)
								return v86
							}
						}
					}
				} else {
					if v30 == int32(0) {
						v86 = v77
						m.G0 = v12 + int32(16)
						return v86
					} else {
						F_wolfSSL_Free(m, v30)
						mBase = m.M
						v83 = m.ExcPending
						if v83 != 0 {
							return int32(0)
						} else {
							v86 = v77
							m.G0 = v12 + int32(16)
							return v86
						}
					}
				}
			} else {
				v38 = F_wolfSSL_Malloc(m, v27<<(uint(int32(2))%32))
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					return int32(0)
				} else {
					if v38 == int32(0) {
						v61 = int32(0)
						v63 = v61
						v64 = int32(-125)
						v65 = v61
					} else {
						if v29 != 0 {
							base.MemoryFill(m, v30, int32(0), v29)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = int32(200704)
						v46 = F_SetNameRdnItems(m, v30, v38, v27, l2)
						mBase = m.M
						if v46 == v27 {
							v58 = F_SizeASN_Items(m, v38, v30, v27, v12+int32(12))
							mBase = m.M
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
							v63 = v59
							v64 = v58
							v65 = v38
						} else {
							v48 = int32(0)
							if v48 < v46 {
								v63 = v48
								v64 = int32(-132)
								v65 = v38
							} else {
								if v46 == int32(0) {
									v58 = F_SizeASN_Items(m, v38, v30, v27, v12+int32(12))
									mBase = m.M
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
									v63 = v59
									v64 = v58
									v65 = v38
								} else {
									v63 = v48
									v64 = v46
									v65 = v38
								}
							}
						}
					}
					if base.Ui32(l1) < base.Ui32(v63) {
						v70 = int32(-132)
					} else {
						v70 = int32(0)
					}
					if v64 != 0 {
						v71 = v64
					} else {
						v71 = v70
					}
					if l0 != 0 {
						v72 = v71
					} else {
						v72 = v64
					}
					if v72 != 0 {
						v73 = v72
					} else {
						v73 = v63
					}
					if l0 == int32(0) {
						v77 = v73
					} else {
						if v72 != 0 {
							v77 = v73
						} else {
							v76 = F_SetASN_Items(m, v65, v30, v27, l0)
							mBase = m.M
							v77 = v76
						}
					}
					if v65 != 0 {
						F_wolfSSL_Free(m, v65)
						mBase = m.M
						v79 = m.ExcPending
						if v79 != 0 {
							return int32(0)
						} else {
							if v30 == int32(0) {
								v86 = v77
								m.G0 = v12 + int32(16)
								return v86
							} else {
								F_wolfSSL_Free(m, v30)
								mBase = m.M
								v83 = m.ExcPending
								if v83 != 0 {
									return int32(0)
								} else {
									v86 = v77
									m.G0 = v12 + int32(16)
									return v86
								}
							}
						}
					} else {
						if v30 == int32(0) {
							v86 = v77
							m.G0 = v12 + int32(16)
							return v86
						} else {
							F_wolfSSL_Free(m, v30)
							mBase = m.M
							v83 = m.ExcPending
							if v83 != 0 {
								return int32(0)
							} else {
								v86 = v77
								m.G0 = v12 + int32(16)
								return v86
							}
						}
					}
				}
			}
		}
	}
}
func F_SetNameRdnItems(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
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
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v142 int32
	_ = v142
	var v170 int32
	_ = v170
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v226 int32
	_ = v226
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v288 int32
	_ = v288
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v335 int32
	_ = v335
	var v344 int32
	_ = v344
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v385, v385__h uint64
	_, _ = v385, v385__h
	var v390 int32
	_ = v390
	var v413 int32
	_ = v413
	var v441 int32
	_ = v441
	var v456 int32
	_ = v456
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v486 int32
	_ = v486
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v504, v504__h uint64
	_, _ = v504, v504__h
	var v509 int32
	_ = v509
	var v524 int32
	_ = v524
	var v537 int32
	_ = v537
	var v539 int32
	_ = v539
	var v565 int32
	_ = v565
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v604 int32
	_ = v604
	var v607 int32
	_ = v607
	var v612 int32
	_ = v612
	var v622 int32
	_ = v622
	var v654 int32
	_ = v654
	var v655 int32
	_ = v655
	var v656 int32
	_ = v656
	var v659 int32
	_ = v659
	var v661 int32
	_ = v661
	var v662, v662__h uint64
	_, _ = v662, v662__h
	var v667 int32
	_ = v667
	var v688 int32
	_ = v688
	var v716 int32
	_ = v716
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v755 int32
	_ = v755
	var v758 int32
	_ = v758
	var v763 int32
	_ = v763
	var v772 int32
	_ = v772
	var v807 int32
	_ = v807
	var v833 int32
	_ = v833
	var v842 int32
	_ = v842
	v5 = int32(0)
	v32 = m.G0
	v34 = v32 + int32(-64)
	m.G0 = v34
	if l3 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v36 = F_strlen(m, l3)
	mBase = m.M
	v37 = v36
	goto L3
L2:
	;
	v37 = v5
	goto L3
L3:
	;
	v39 = l3 + int32(130)
	v41 = l3 + int32(195)
	v43 = l3 + int32(260)
	v45 = l3 + int32(325)
	v47 = l3 + int32(390)
	v49 = l3 + int32(455)
	v51 = l3 + int32(520)
	v53 = l3 + int32(585)
	v55 = l3 + int32(650)
	v57 = l3 + int32(715)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = v37
	v60 = l3 + int32(65)
	v61 = F_strlen(m, v60)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4))) = v61
	v63 = F_strlen(m, v39)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4))) = v63
	v65 = F_strlen(m, v41)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 4))) = v65
	v67 = F_strlen(m, v43)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4))) = v67
	v69 = F_strlen(m, v45)
	mBase = m.M
	v70 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 24, 4))) = v70
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 20, 4))) = v69
	v73 = F_strlen(m, v47)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 28, 4))) = v73
	v75 = F_strlen(m, v49)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 32, 4))) = v75
	v77 = F_strlen(m, v51)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 36, 4))) = v77
	v79 = F_strlen(m, v55)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 40, 4))) = v79
	v81 = F_strlen(m, v57)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 44, 4))) = v81
	v83 = F_strlen(m, v53)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 48, 4))) = v83
	v89 = base.B2i32(l0 != v70) & base.B2i32(l1 != v70)
	v91 = l3 + int32(860)
	v93 = l2 - int32(4)
	v95 = l3 + int32(780)
	v103 = int32(1)
	v110 = v5
	goto L4
L4:
	;
	v131 = v110*int32(3) + int32(15939952)
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 2, 1))))
	v134 = base.B2i32(v110 == int32(6))
	if v134 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	m.G0 = v34 - int32(-64)
	return v842
L6:
	;
	goto L5
L7:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v110<<(uint(int32(2))%32))), 0, 4)))
	if v441 != 0 {
		goto L45
	} else {
		goto L46
	}
L8:
	;
	v142 = int32(-1)
	goto L11
L9:
	;
	goto L10
L10:
	;
	v260 = int32(-1)
	v262 = v103
	goto L25
L11:
	;
	v170 = v142 + int32(1)
	if v142 <= int32(2) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v413 = v103
	goto L7
L13:
	;
	if int32(0) <= v226 {
		v142 = v226
		goto L11
	} else {
		goto L24
	}
L14:
	;
	v180 = v91 + v142*int32(76)
	v181 = v170
	goto L17
L15:
	;
	goto L16
L16:
	;
	if v170 == int32(4) {
		v413 = v103
		goto L7
	} else {
		goto L23
	}
L17:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180-int32(4))), 0, 4)))
	if v209 <= int32(0) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v413 = v103
	goto L7
L19:
	;
	v217 = v181 + int32(1)
	if v217 != int32(4) {
		v180 = v180 + int32(76)
		v181 = v217
		goto L17
	} else {
		goto L22
	}
L20:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	if v212 != v132 {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v226 = v181
	goto L13
L22:
	;
	goto L18
L23:
	;
	v226 = v170
	goto L13
L24:
	;
	goto L12
L25:
	;
	v288 = v260 + int32(1)
	if v260 <= int32(2) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	if v344 < int32(0) {
		v413 = v262
		goto L7
	} else {
		goto L38
	}
L28:
	;
	v298 = v91 + v260*int32(76)
	v299 = v288
	goto L31
L29:
	;
	goto L30
L30:
	;
	if v288 == int32(4) {
		v413 = v262
		goto L7
	} else {
		goto L37
	}
L31:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298-int32(4))), 0, 4)))
	if v327 <= int32(0) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v413 = v262
	goto L7
L33:
	;
	v335 = v299 + int32(1)
	if v335 != int32(4) {
		v298 = v298 + int32(76)
		v299 = v335
		goto L31
	} else {
		goto L36
	}
L34:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 4)))
	if v330 != v132 {
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v344 = v299
	goto L27
L36:
	;
	goto L32
L37:
	;
	v344 = v288
	goto L27
L38:
	;
	if v89 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	if v93 < v262 {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	goto L41
L41:
	;
	v260 = v344
	v262 = v262 + int32(4)
	goto L25
L42:
	;
	v842 = int32(-132)
	goto L6
L43:
	;
	goto L44
L44:
	;
	v377 = v95 + v344*int32(76)
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 0, 4)))
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 8, 4)))
	v382 = l1 + v262<<(uint(int32(2))%32)
	v384 = int32(0)
	base.Simd_p_fx878(m, v382)
	v390 = l0 + v262*int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 52, 4))) = int32(10)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 48, 4))) = int32(15940451)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 13, 1))) = uint8(v379)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 68, 4))) = v377 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 72, 4))) = v378
	goto L41
L45:
	;
	if l0 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	v524 = v413
	goto L47
L47:
	;
	if v134 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L48:
	;
	v524 = v413 + int32(4)
	goto L47
L49:
	;
	if v93 < v413 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v842 = int32(-132)
	goto L6
L51:
	;
	goto L52
L52:
	;
	switch v132 - int32(3) {
	case 0:
		goto L59
	case 1:
		goto L62
	case 2:
		goto L58
	case 3:
		goto L66
	case 4:
		goto L63
	case 5:
		goto L65
	case 6:
		goto L64
	case 7:
		goto L61
	case 8:
		goto L60
	case 9, 10, 11, 12, 13:
		goto L56
	case 14:
		goto L57
	case 15:
		goto L69
	case 16:
		goto L67
	case 17:
		goto L68
	default:
		goto L70
	}
L53:
	;
	v501 = l1 + v413<<(uint(int32(2))%32)
	v503 = int32(0)
	base.Simd_p_fx878(m, v501)
	v509 = l0 + v413*int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 52, 4))) = v496
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 48, 4))) = v495
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 13, 1))) = uint8(v497)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 68, 4))) = v498
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 72, 4))) = v441
	goto L48
L54:
	;
	v495 = v489
	v496 = v490
	v497 = v493
	v498 = int32(0)
	goto L53
L55:
	;
	v489 = v486
	v490 = int32(10)
	v493 = int32(0)
	goto L54
L56:
	;
	v489 = v131
	v490 = int32(3)
	v493 = int32(0)
	goto L54
L57:
	;
	v478 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 714, 1))))
	v495 = v131
	v496 = int32(3)
	v497 = v478
	v498 = v55
	goto L53
L58:
	;
	v476 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 584, 1))))
	v495 = v131
	v496 = int32(3)
	v497 = v476
	v498 = v51
	goto L53
L59:
	;
	v474 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 519, 1))))
	v495 = v131
	v496 = int32(3)
	v497 = v474
	v498 = v49
	goto L53
L60:
	;
	v472 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 454, 1))))
	v495 = v131
	v496 = int32(3)
	v497 = v472
	v498 = v47
	goto L53
L61:
	;
	v470 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 389, 1))))
	v495 = v131
	v496 = int32(3)
	v497 = v470
	v498 = v45
	goto L53
L62:
	;
	v468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 324, 1))))
	v495 = v131
	v496 = int32(3)
	v497 = v468
	v498 = v43
	goto L53
L63:
	;
	v466 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 259, 1))))
	v495 = v131
	v496 = int32(3)
	v497 = v466
	v498 = v41
	goto L53
L64:
	;
	v464 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 194, 1))))
	v495 = v131
	v496 = int32(3)
	v497 = v464
	v498 = v39
	goto L53
L65:
	;
	v462 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 129, 1))))
	v495 = v131
	v496 = int32(3)
	v497 = v462
	v498 = v60
	goto L53
L66:
	;
	v460 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 64, 1))))
	v495 = v131
	v496 = int32(3)
	v497 = v460
	v498 = l3
	goto L53
L67:
	;
	v486 = int32(15940471)
	goto L55
L68:
	;
	v486 = int32(15940461)
	goto L55
L69:
	;
	v456 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 649, 1))))
	v495 = int32(15940441)
	v496 = int32(10)
	v497 = v456
	v498 = v53
	goto L53
L70:
	;
	switch v132 - int32(152) {
	case 0:
		v495 = int32(15940432)
		v496 = int32(9)
		v497 = int32(22)
		v498 = v57
		goto L53
	case 1:
		goto L48
	default:
		goto L56
	}
L71:
	;
	v833 = v110 + int32(1)
	if v833 != int32(13) {
		v103 = v807
		v110 = v833
		goto L4
	} else {
		goto L110
	}
L72:
	;
	v537 = int32(-1)
	v539 = v524
	goto L75
L73:
	;
	goto L74
L74:
	;
	v688 = int32(-1)
	goto L96
L75:
	;
	v565 = v537 + int32(1)
	if v537 <= int32(2) {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	if v622 < int32(0) {
		v807 = v539
		goto L71
	} else {
		goto L89
	}
L78:
	;
	v575 = v91 + v537*int32(76)
	v576 = v565
	goto L81
L79:
	;
	goto L80
L80:
	;
	if v565 == int32(4) {
		v807 = v539
		goto L71
	} else {
		goto L88
	}
L81:
	;
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575-int32(4))), 0, 4)))
	if int32(0) < v604 {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	v807 = v539
	goto L71
L83:
	;
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 0, 4)))
	if v607 == v132 {
		v622 = v576
		goto L77
	} else {
		goto L86
	}
L84:
	;
	goto L85
L85:
	;
	v612 = v576 + int32(1)
	if v612 != int32(4) {
		v575 = v575 + int32(76)
		v576 = v612
		goto L81
	} else {
		goto L87
	}
L86:
	;
	goto L85
L87:
	;
	goto L82
L88:
	;
	v622 = v565
	goto L77
L89:
	;
	if v89 != 0 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	if v93 < v539 {
		goto L93
	} else {
		goto L94
	}
L91:
	;
	goto L92
L92:
	;
	v537 = v622
	v539 = v539 + int32(4)
	goto L75
L93:
	;
	v842 = int32(-132)
	goto L6
L94:
	;
	goto L95
L95:
	;
	v654 = v95 + v622*int32(76)
	v655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 0, 4)))
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 8, 4)))
	v659 = l1 + v539<<(uint(int32(2))%32)
	v661 = int32(0)
	base.Simd_p_fx878(m, v659)
	v667 = l0 + v539*int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 52, 4))) = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 48, 4))) = v131
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 13, 1))) = uint8(v656)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 68, 4))) = v654 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 72, 4))) = v655
	goto L92
L96:
	;
	v716 = v688 + int32(1)
	if v688 <= int32(2) {
		goto L99
	} else {
		goto L100
	}
L97:
	;
	v807 = v524
	goto L71
L98:
	;
	if int32(0) <= v772 {
		v688 = v772
		goto L96
	} else {
		goto L109
	}
L99:
	;
	v726 = v91 + v688*int32(76)
	v727 = v716
	goto L102
L100:
	;
	goto L101
L101:
	;
	if v716 == int32(4) {
		v807 = v524
		goto L71
	} else {
		goto L108
	}
L102:
	;
	v755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v726-int32(4))), 0, 4)))
	if v755 <= int32(0) {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	v807 = v524
	goto L71
L104:
	;
	v763 = v727 + int32(1)
	if v763 != int32(4) {
		v726 = v726 + int32(76)
		v727 = v763
		goto L102
	} else {
		goto L107
	}
L105:
	;
	v758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v726)), 0, 4)))
	if v758 != v132 {
		goto L104
	} else {
		goto L106
	}
L106:
	;
	v772 = v727
	goto L98
L107:
	;
	goto L103
L108:
	;
	v772 = v716
	goto L98
L109:
	;
	goto L97
L110:
	;
	v842 = v807
	goto L6
}
