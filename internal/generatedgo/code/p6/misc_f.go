package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_FillSigner(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69, v69__h uint64
	_, _ = v69, v69__h
	var v73, v73__h uint64
	_, _ = v73, v73__h
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v81, v81__h uint64
	_, _ = v81, v81__h
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	v3 = l2
	v6 = int32(-173)
	if l0 == int32(0) {
		v109 = v6
	} else {
		if l1 == int32(0) {
			v109 = v6
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 892, 4)))
			v16 = int32(0)
			v18 = m.G0
			v20 = v18 - int32(112)
			m.G0 = v20
			v24 = F_wc_InitSha_ex(m, v20, v16, int32(-2))
			mBase = m.M
			if v24 == v16 {
				v27 = F_wc_ShaUpdate(m, v20, l1+int32(860), v13)
				mBase = m.M
				if v27 == int32(0) {
					v30 = F_wc_ShaFinal(m, v20, l0+int32(96))
					mBase = m.M
					v31 = v30
				} else {
					v31 = v27
				}
				v32 = v31
			} else {
				v32 = v24
			}
			m.G0 = v20 + int32(112)
			if v32 != 0 {
				v109 = v32
			} else {
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v36
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				if v38 != 0 {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v39
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v41
				} else {
				}
				v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1316, 1))))
				if v43&int32(1) != 0 {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v46
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v48
				} else {
				}
				v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1006, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))) = uint16(v50)
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1316, 4)))
				v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))))
				v60 = int32(base.Ui32(v52)>>(uint(int32(17))%32))&int32(1) | v57&int32(254)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))) = uint8(v60)
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v62
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v64
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 956, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v66
				base.Simd_p_fx786(m, l1, l0)
				v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v76
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v78
				base.Simd_p_fx787(m, l1, l0)
				v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1316, 1))))
				if v85&int32(128) != 0 {
					v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1010, 2))))
					v89 = v88
				} else {
					v89 = int32(65535)
				}
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v89)
				v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1012, 1))))
				v92 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = v92
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v91)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4))) = v92
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v92
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v92
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8))) = int64(0)
				v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1316, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1316, 4))) = v104 & int32(-2)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))) = uint8(v3)
				v109 = v92
			}
		}
	}
	return v109
}
func F_FindSuite(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	v8 = int32(-371)
	if l0 == int32(0) {
		v44 = v8
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v44
L2:
	;
	v11 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if v11 == int32(0) {
		v44 = v8
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v14 = int32(-501)
	if v11 == int32(1) {
		v44 = v14
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v23 = int32(0)
	goto L5
L5:
	;
	v27 = l0 + v23
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(4))), 0, 1))))
	if v30 != l1 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v44 = v14
	goto L1
L7:
	;
	v38 = v23 + int32(2)
	if v38 < v11-int32(1) {
		v23 = v38
		goto L5
	} else {
		goto L10
	}
L8:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(5))), 0, 1))))
	if v34 != l2 {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	return v23
L10:
	;
	goto L6
}
func F_ForceZero(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	v5 = base.AtomicFence(m)
	if l0&int32(3) == int32(0) {
		v54 = l0
		v55 = l1
		if base.Ui32(int32(4)) <= base.Ui32(v55) {
			v61 = v55 & int32(-4)
			if v61 != 0 {
				base.MemoryFill(m, v54, int32(0), v61)
			} else {
			}
			v67 = v54 + v61
			v68 = v55 & int32(3)
		} else {
			v67 = v54
			v68 = v55
		}
		if v68 == int32(0) {
		} else {
			if v68 == int32(0) {
			} else {
				base.MemoryFill(m, v67, int32(0), v68)
			}
		}
		v76 = base.AtomicFence(m)
	} else {
		if l1 == int32(0) {
		} else {
			v12 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v12)
			v14 = int32(1)
			v15 = l1 - v14
			v17 = l0 + v14
			if v17&int32(3) == v12 {
				v54 = v17
				v55 = v15
				if base.Ui32(int32(4)) <= base.Ui32(v55) {
					v61 = v55 & int32(-4)
					if v61 != 0 {
						base.MemoryFill(m, v54, int32(0), v61)
					} else {
					}
					v67 = v54 + v61
					v68 = v55 & int32(3)
				} else {
					v67 = v54
					v68 = v55
				}
				if v68 == int32(0) {
				} else {
					if v68 == int32(0) {
					} else {
						base.MemoryFill(m, v67, int32(0), v68)
					}
				}
				v76 = base.AtomicFence(m)
			} else {
				if v15 == int32(0) {
				} else {
					v24 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))) = uint8(v24)
					v26 = int32(2)
					v27 = l1 - v26
					v29 = l0 + v26
					if v29&int32(3) == v24 {
						v54 = v29
						v55 = v27
						if base.Ui32(int32(4)) <= base.Ui32(v55) {
							v61 = v55 & int32(-4)
							if v61 != 0 {
								base.MemoryFill(m, v54, int32(0), v61)
							} else {
							}
							v67 = v54 + v61
							v68 = v55 & int32(3)
						} else {
							v67 = v54
							v68 = v55
						}
						if v68 == int32(0) {
						} else {
							if v68 == int32(0) {
							} else {
								base.MemoryFill(m, v67, int32(0), v68)
							}
						}
						v76 = base.AtomicFence(m)
					} else {
						if v27 == int32(0) {
						} else {
							v36 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))) = uint8(v36)
							v38 = int32(3)
							v39 = l1 - v38
							v41 = l0 + v38
							if v41&v38 == v36 {
								v54 = v41
								v55 = v39
								if base.Ui32(int32(4)) <= base.Ui32(v55) {
									v61 = v55 & int32(-4)
									if v61 != 0 {
										base.MemoryFill(m, v54, int32(0), v61)
									} else {
									}
									v67 = v54 + v61
									v68 = v55 & int32(3)
								} else {
									v67 = v54
									v68 = v55
								}
								if v68 == int32(0) {
								} else {
									if v68 == int32(0) {
									} else {
										base.MemoryFill(m, v67, int32(0), v68)
									}
								}
								v76 = base.AtomicFence(m)
							} else {
								if v39 == int32(0) {
								} else {
									v48 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))) = uint8(v48)
									v50 = int32(4)
									v54 = l0 + v50
									v55 = l1 - v50
									if base.Ui32(int32(4)) <= base.Ui32(v55) {
										v61 = v55 & int32(-4)
										if v61 != 0 {
											base.MemoryFill(m, v54, int32(0), v61)
										} else {
										}
										v67 = v54 + v61
										v68 = v55 & int32(3)
									} else {
										v67 = v54
										v68 = v55
									}
									if v68 == int32(0) {
									} else {
										if v68 == int32(0) {
										} else {
											base.MemoryFill(m, v67, int32(0), v68)
										}
									}
									v76 = base.AtomicFence(m)
								}
							}
						}
					}
				}
			}
		}
	}
	return
}
func F___fgetwc_unlocked(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v115 int32
	_ = v115
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v154 int32
	_ = v154
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v223 int32
	_ = v223
	var v234 int32
	_ = v234
	var v239 int32
	_ = v239
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v279 int32
	_ = v279
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v305 int32
	_ = v305
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v336 int32
	_ = v336
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
	var v361 int32
	_ = v361
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v393 int32
	_ = v393
	var v404 int32
	_ = v404
	var v409 int32
	_ = v409
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v449 int32
	_ = v449
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v475 int32
	_ = v475
	var v487 int32
	_ = v487
	var v491 int32
	_ = v491
	var v506 int32
	_ = v506
	var v509 int32
	_ = v509
	var v512 int32
	_ = v512
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v530 int32
	_ = v530
	var v534 int32
	_ = v534
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v11 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v15 = int32(18769992)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v15
	v18 = v15
	goto L3
L2:
	;
	v18 = v11
	goto L3
L3:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v19 <= int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v23 < int32(0) {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	goto L6
L6:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v49
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v51 == v52 {
		goto L28
	} else {
		goto L29
	}
L7:
	;
	goto L6
L8:
	;
	v28 = int32(0)
	goto L10
L9:
	;
	v27 = F___lockfile(m, l0)
	mBase = m.M
	v28 = v27
	goto L10
L10:
	;
	v29 = int32(0)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v31 == v29 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18769992, 0, 4)))
	if v37 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v40 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	v38 = int32(8960528)
	goto L16
L15:
	;
	v38 = int32(8960504)
	goto L16
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v38
	goto L13
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = int32(1)
	goto L19
L18:
	;
	goto L19
L19:
	;
	if base.B2i32(v28 == v29) == int32(0) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	F___unlockfile(m, l0)
	mBase = m.M
	goto L22
L21:
	;
	goto L22
L22:
	;
	goto L7
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v18
	m.G0 = v8 + int32(32)
	return v534
L24:
	;
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4)))
	v534 = v530
	goto L23
L25:
	;
	v534 = int32(-1)
	goto L23
L26:
	;
	v196 = v8 + int32(28)
	v198 = v8 + int32(15)
	v201 = v8 + int32(16)
	if v201 != 0 {
		goto L77
	} else {
		goto L78
	}
L27:
	;
	v186 = F___uflow(m, l0)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L72
	} else {
		goto L73
	}
L28:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = int64(0)
	goto L27
L29:
	;
	goto L30
L30:
	;
	v57 = v8 + int32(28)
	v58 = v52 - v51
	if v51 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v165 != int32(-1) {
		goto L65
	} else {
		goto L66
	}
L32:
	;
	v165 = int32(0)
	goto L31
L33:
	;
	goto L34
L34:
	;
	if v58 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v165 = v161
	goto L31
L36:
	;
	v154 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4))) = int32(25)
	v161 = int32(-1)
	goto L35
L37:
	;
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
	v67 = base.I32_extend8_s(v66)
	if int32(0) <= v67 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	if v57 != 0 {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	goto L40
L40:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18769992, 0, 4)))
	if v74 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4))) = v66
	goto L43
L42:
	;
	goto L43
L43:
	;
	v165 = base.B2i32(v67 != int32(0))
	goto L31
L44:
	;
	if v57 == int32(0) {
		v161 = int32(1)
		goto L35
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	v85 = v66 - int32(194)
	if base.Ui32(int32(50)) < base.Ui32(v85) {
		goto L36
	} else {
		goto L48
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4))) = v67 & int32(57343)
	v165 = int32(1)
	goto L31
L48:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85<<(uint(int32(2))%32))), 8960560, 4)))
	if base.Ui32(v58) <= base.Ui32(int32(3)) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v93 = int32(6)
	if v90<<(uint(v58*v93-v93)%32) < int32(0) {
		goto L36
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1, 1))))
	v102 = int32(base.Ui32(v100) >> (uint(int32(3)) % 32))
	if base.Ui32(int32(7)) < base.Ui32(v102-int32(16)|(v102+v90>>(uint(int32(26))%32))) {
		goto L36
	} else {
		goto L53
	}
L52:
	;
	goto L51
L53:
	;
	v115 = v100 - int32(128) | v90<<(uint(int32(6))%32)
	if int32(0) <= v115 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	if v57 == int32(0) {
		v161 = int32(2)
		goto L35
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2, 1))))
	v125 = v123 - int32(128)
	if base.Ui32(int32(63)) < base.Ui32(v125) {
		goto L36
	} else {
		goto L58
	}
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4))) = v115
	v165 = int32(2)
	goto L31
L58:
	;
	v129 = v115 << (uint(int32(6)) % 32)
	v130 = v125 | v129
	if int32(0) <= v129 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	if v57 == int32(0) {
		v161 = int32(3)
		goto L35
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 3, 1))))
	v140 = v138 - int32(128)
	if base.Ui32(int32(63)) < base.Ui32(v140) {
		goto L36
	} else {
		goto L63
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4))) = v130
	v165 = int32(3)
	goto L31
L63:
	;
	if v57 == int32(0) {
		v161 = int32(4)
		goto L35
	} else {
		goto L64
	}
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4))) = v140 | v130<<(uint(int32(6))%32)
	v165 = int32(4)
	goto L31
L65:
	;
	v169 = int32(1)
	if base.Ui32(v165) <= base.Ui32(v169) {
		goto L68
	} else {
		goto L69
	}
L66:
	;
	goto L67
L67:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = int64(0)
	if v175 == v166 {
		goto L27
	} else {
		goto L71
	}
L68:
	;
	v172 = v169
	goto L70
L69:
	;
	v172 = v165
	goto L70
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v166 + v172
	goto L24
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v166 + int32(1)
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))) = uint8(v182)
	goto L26
L72:
	;
	return int32(0)
L73:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))) = uint8(v186)
	if v186 < int32(0) {
		goto L25
	} else {
		goto L74
	}
L74:
	;
	goto L26
L75:
	;
	goto L115
L76:
	;
	switch v336 + int32(2) {
	case 0:
		goto L75
	case 1:
		v534 = v336
		goto L23
	default:
		goto L24
	}
L77:
	;
	v207 = v201
	goto L79
L78:
	;
	v207 = int32(18966972)
	goto L79
L79:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 4)))
	if v198 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 4))) = v321
	v336 = int32(-2)
	goto L76
L81:
	;
	v336 = v317
	goto L76
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 4))) = int32(0)
	v305 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = int32(25)
	v317 = int32(-1)
	goto L81
L83:
	;
	if v208 != 0 {
		goto L82
	} else {
		goto L86
	}
L84:
	;
	goto L85
L85:
	;
	goto L87
L86:
	;
	v336 = int32(0)
	goto L76
L87:
	;
	if v208 != 0 {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 1))))
	v252 = int32(base.Ui32(v250) >> (uint(int32(3)) % 32))
	if base.Ui32(int32(7)) < base.Ui32(v252-int32(16)|(v208>>(uint(int32(26))%32)+v252)) {
		goto L82
	} else {
		goto L104
	}
L89:
	;
	goto L88
L90:
	;
	goto L91
L91:
	;
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 1))))
	v216 = base.I32_extend8_s(v215)
	if int32(0) <= v216 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	if v196 != 0 {
		goto L95
	} else {
		goto L96
	}
L93:
	;
	goto L94
L94:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18769992, 0, 4)))
	if v223 == int32(0) {
		goto L98
	} else {
		goto L99
	}
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = v215
	goto L97
L96:
	;
	goto L97
L97:
	;
	v336 = base.B2i32(v216 != int32(0))
	goto L76
L98:
	;
	if v196 == int32(0) {
		v317 = int32(1)
		goto L81
	} else {
		goto L101
	}
L99:
	;
	goto L100
L100:
	;
	v234 = v215 - int32(194)
	if base.Ui32(int32(50)) < base.Ui32(v234) {
		goto L82
	} else {
		goto L102
	}
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = v216 & int32(57343)
	v336 = int32(1)
	goto L76
L102:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234<<(uint(int32(2))%32))), 8960560, 4)))
	v321 = v239
	goto L80
L104:
	;
	v266 = int32(0)
	v268 = v208
	v269 = v250
	v270 = v8 + int32(16)
	goto L105
L105:
	;
	v279 = v269&int32(255) - int32(128) | v268<<(uint(int32(6))%32)
	if int32(0) <= v279 {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	goto L82
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 4))) = int32(0)
	if v196 != 0 {
		goto L110
	} else {
		goto L111
	}
L108:
	;
	goto L109
L109:
	;
	if v266 == int32(0) {
		v321 = v279
		goto L80
	} else {
		goto L113
	}
L110:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = v279
	goto L112
L111:
	;
	goto L112
L112:
	;
	v336 = int32(1) - v266
	goto L76
L113:
	;
	v288 = int32(1)
	v290 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 1))))
	if v290 < int32(-64) {
		v266 = v266 - v288
		v268 = v279
		v269 = v290
		v270 = v270 + v288
		goto L105
	} else {
		goto L114
	}
L114:
	;
	goto L106
L115:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v344 != v345 {
		goto L118
	} else {
		goto L119
	}
L116:
	;
	v509 = int32(-1)
	if v506 != v509 {
		goto L24
	} else {
		goto L163
	}
L117:
	;
	v366 = v8 + int32(28)
	v368 = v8 + int32(15)
	v371 = v8 + int32(16)
	if v371 != 0 {
		goto L124
	} else {
		goto L125
	}
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v344 + int32(1)
	v350 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))) = uint8(v350)
	goto L117
L119:
	;
	goto L120
L120:
	;
	v352 = F___uflow(m, l0)
	mBase = m.M
	v353 = m.ExcPending
	if v353 != 0 {
		goto L72
	} else {
		goto L121
	}
L121:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))) = uint8(v352)
	if int32(0) <= v352 {
		goto L117
	} else {
		goto L122
	}
L122:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v357 | int32(32)
	v361 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 4))) = int32(25)
	goto L25
L123:
	;
	if v506 == int32(-2) {
		goto L115
	} else {
		goto L162
	}
L124:
	;
	v377 = v371
	goto L126
L125:
	;
	v377 = int32(18966972)
	goto L126
L126:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 0, 4)))
	if v368 == int32(0) {
		goto L130
	} else {
		goto L131
	}
L127:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 0, 4))) = v491
	v506 = int32(-2)
	goto L123
L128:
	;
	v506 = v487
	goto L123
L129:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 0, 4))) = int32(0)
	v475 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 0, 4))) = int32(25)
	v487 = int32(-1)
	goto L128
L130:
	;
	if v378 != 0 {
		goto L129
	} else {
		goto L133
	}
L131:
	;
	goto L132
L132:
	;
	goto L134
L133:
	;
	v506 = int32(0)
	goto L123
L134:
	;
	if v378 != 0 {
		goto L136
	} else {
		goto L137
	}
L135:
	;
	v420 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 0, 1))))
	v422 = int32(base.Ui32(v420) >> (uint(int32(3)) % 32))
	if base.Ui32(int32(7)) < base.Ui32(v422-int32(16)|(v378>>(uint(int32(26))%32)+v422)) {
		goto L129
	} else {
		goto L151
	}
L136:
	;
	goto L135
L137:
	;
	goto L138
L138:
	;
	v385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 0, 1))))
	v386 = base.I32_extend8_s(v385)
	if int32(0) <= v386 {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	if v366 != 0 {
		goto L142
	} else {
		goto L143
	}
L140:
	;
	goto L141
L141:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18769992, 0, 4)))
	if v393 == int32(0) {
		goto L145
	} else {
		goto L146
	}
L142:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4))) = v385
	goto L144
L143:
	;
	goto L144
L144:
	;
	v506 = base.B2i32(v386 != int32(0))
	goto L123
L145:
	;
	if v366 == int32(0) {
		v487 = int32(1)
		goto L128
	} else {
		goto L148
	}
L146:
	;
	goto L147
L147:
	;
	v404 = v385 - int32(194)
	if base.Ui32(int32(50)) < base.Ui32(v404) {
		goto L129
	} else {
		goto L149
	}
L148:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4))) = v386 & int32(57343)
	v506 = int32(1)
	goto L123
L149:
	;
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404<<(uint(int32(2))%32))), 8960560, 4)))
	v491 = v409
	goto L127
L151:
	;
	v436 = int32(0)
	v438 = v378
	v439 = v420
	v440 = v8 + int32(16)
	goto L152
L152:
	;
	v449 = v439&int32(255) - int32(128) | v438<<(uint(int32(6))%32)
	if int32(0) <= v449 {
		goto L154
	} else {
		goto L155
	}
L153:
	;
	goto L129
L154:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 0, 4))) = int32(0)
	if v366 != 0 {
		goto L157
	} else {
		goto L158
	}
L155:
	;
	goto L156
L156:
	;
	if v436 == int32(0) {
		v491 = v449
		goto L127
	} else {
		goto L160
	}
L157:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4))) = v449
	goto L159
L158:
	;
	goto L159
L159:
	;
	v506 = int32(1) - v436
	goto L123
L160:
	;
	v458 = int32(1)
	v460 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 0, 1))))
	if v460 < int32(-64) {
		v436 = v436 - v458
		v438 = v449
		v439 = v460
		v440 = v440 + v458
		goto L152
	} else {
		goto L161
	}
L161:
	;
	goto L153
L162:
	;
	goto L116
L163:
	;
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v512 | int32(32)
	v516 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))))
	v517 = F_ungetc(m, v516, l0)
	mBase = m.M
	v518 = m.ExcPending
	if v518 != 0 {
		goto L72
	} else {
		goto L164
	}
L164:
	;
	v534 = v509
	goto L23
}
func F___floatunsitf(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int64
	_ = v12
	var v13 int64
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v29 int64
	_ = v29
	var v37 int64
	_ = v37
	var v38 int64
	_ = v38
	var v42 int64
	_ = v42
	var v51 int64
	_ = v51
	var v53 int64
	_ = v53
	var v54 int64
	_ = v54
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	if l1 == int32(0) {
		v53 = int64(0)
		v54 = int64(0)
	} else {
		v12 = base.I64_extend_i32_u(l1)
		v13 = int64(0)
		v15 = base.I32_clz(l1)
		v18 = int32(112) - (v15 ^ int32(31))
		if v18&int32(64) != 0 {
			v37 = int64(0)
			v38 = v12 << (uint(base.I64_extend_i32_u(v18+int32(-64))) % 64)
		} else {
			if v18 == int32(0) {
				v37 = v12
				v38 = v13
			} else {
				v29 = base.I64_extend_i32_u(v18)
				v37 = v12 << (uint(v29) % 64)
				v38 = v13<<(uint(v29)%64) | int64(base.Ui64(v12)>>(uint(base.I64_extend_i32_u(int32(64)-v18))%64))
			}
		}
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 8))) = v37
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8))) = v38
		v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8)))
		v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 8)))
		v53 = v42 ^ int64(281474976710656) + base.I64_extend_i32_u(int32(16414)-v15)<<(uint(int64(48))%64)
		v54 = v51
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v54
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v53
	m.G0 = v7 + int32(16)
	return
}
func F___fmodeflags(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v10 = base.B2i32(v8 == int32(114))
	if v8 == int32(114) {
		v11 = int32(67108864)
	} else {
		v11 = int32(268435456)
	}
	v12 = int32(43)
	v13 = F___strchrnul(m, l0, v12)
	mBase = m.M
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))))
	if v15 == v12 {
		v19 = v13
	} else {
		v19 = int32(0)
	}
	if v19 != 0 {
		v20 = int32(335544320)
	} else {
		v20 = v11
	}
	v23 = int32(120)
	v24 = F___strchrnul(m, l0, v23)
	mBase = m.M
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	if v26 == v23 {
		v30 = v24
	} else {
		v30 = int32(0)
	}
	if v30 != 0 {
		v31 = v20 | int32(16384)
	} else {
		v31 = v20
	}
	v34 = int32(101)
	v35 = F___strchrnul(m, l0, v34)
	mBase = m.M
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	if v37 == v34 {
		v41 = v35
	} else {
		v41 = int32(0)
	}
	if v41 != 0 {
		v42 = v31 | int32(1073741824)
	} else {
		v42 = v31
	}
	if v8 == int32(114) {
		v45 = v42
	} else {
		v45 = v42 | int32(4096)
	}
	if v8 == int32(119) {
		v50 = v45 | int32(32768)
	} else {
		v50 = v45
	}
	return v50 | base.B2i32(v8 == int32(97))
}
func F___fseeko_unlocked(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int64
	_ = v13
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v23 int32
	_ = v23
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v2 == v3 {
		v11 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v11
		v13 = int64(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v13
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
		v18 = m.T0[v17].(func(*base.Module, int32, int64, int32) int64)(m, l0, v13, v11)
		mBase = m.M
		if v18 < v13 {
			return
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(0)
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v23 & int32(-17)
			return
		}
	} else {
		v5 = int32(0)
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v8 = m.T0[v7].(func(*base.Module, int32, int32, int32) int32)(m, l0, v5, v5)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			if v10 != 0 {
				v11 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v11
				v13 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v13
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
				v18 = m.T0[v17].(func(*base.Module, int32, int64, int32) int64)(m, l0, v13, v11)
				mBase = m.M
				if v18 < v13 {
					return
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(0)
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v23 & int32(-17)
					return
				}
			} else {
				return
			}
		}
	}
}
func F_fclose(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v153 int64
	_ = v153
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v165 int64
	_ = v165
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v7 < int32(0) {
		v70 = int32(0)
	} else {
		v15 = m.G1
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(4))), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
		if v19 == v20&int32(-1073741825) {
			v69 = int32(0)
		} else {
			v27 = l0 + int32(72)
			v28 = int32(0)
			v30 = base.AtomicRmwCmpxchg32(m, v27, v28, v28, v19)
			if v30 == v28 {
			} else {
				v33 = int32(0)
				v35 = v19 | int32(1073741824)
				v37 = base.AtomicRmwCmpxchg32(m, v27, v33, v33, v35)
				if v37 == v33 {
				} else {
					v40 = v37
					for {
						if v40&int32(1073741824) != 0 {
							v52 = v40
							F___wait(m, v27, int32(0), v52)
							mBase = m.M
						} else {
							v48 = v40 | int32(1073741824)
							v50 = base.AtomicRmwCmpxchg32(m, v27, int32(0), v40, v48)
							if v50 != v40 {
							} else {
								v52 = v48
								F___wait(m, v27, int32(0), v52)
								mBase = m.M
							}
						}
						v56 = int32(0)
						v58 = base.AtomicRmwCmpxchg32(m, v27, v56, v56, v35)
						if v58 != 0 {
							v40 = v58
							continue
						} else {
							break
						}
						break
					}
				}
			}
			v69 = int32(1)
		}
		v70 = v69
	}
	v73 = F_fflush(m, l0)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		return int32(0)
	} else {
		v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v78 = m.T0[v77].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v79 = m.ExcPending
		if v79 != 0 {
			return int32(0)
		} else {
			if base.B2i32(v70 == int32(0)) == int32(0) {
				v84 = l0 + int32(72)
				for {
					v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
					v88 = int32(0)
					v90 = base.AtomicRmwCmpxchg32(m, v84, v88, v87, v88)
					if v87 != v90 {
						continue
					} else {
						break
					}
					break
				}
				if v87&int32(1073741824) != 0 {
					F___wasilibc_futex_wake_wasix(m, v84, int32(1))
					mBase = m.M
				} else {
				}
			} else {
			}
			v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
			if v96&int32(1) == int32(0) {
				v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
				if v101 != 0 {
					v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
					v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
					if v103 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 120, 4))) = v102
					} else {
					}
					if v102 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 124, 4))) = v103
					} else {
						v106 = m.G1
						v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+int32(4))), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 104, 4))) = v103
					}
				} else {
				}
				F___lock(m, int32(18770020))
				mBase = m.M
				v115 = int32(18770024)
				v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
				v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
				if v117 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 52, 4))) = v116
				} else {
				}
				if v116 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 48, 4))) = v117
				} else {
				}
				v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770024, 0, 4)))
				if l0 == v120 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770024, 0, 4))) = v116
				} else {
				}
				v123 = int32(18770020)
				v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770020, 0, 4)))
				if int32(0) <= v125 {
				} else {
					for {
						v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770020, 0, 4)))
						v134 = base.AtomicRmwCmpxchg32(m, v123, int32(0), v130, v130+int32(2147483647))
						if v130 != v134 {
							continue
						} else {
							break
						}
						break
					}
					if v130 == int32(-2147483647) {
					} else {
						F___wasilibc_futex_wake_wasix(m, v123, int32(1))
						mBase = m.M
					}
				}
				v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
				if v142 == int32(0) {
				} else {
					v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v146 == int32(0) {
					} else {
						v150 = F_malloc_usable_size(m, v142)
						mBase = m.M
						v153 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v150))
					}
				}
				F_dlfree(m, v142)
				mBase = m.M
				if l0 == int32(0) {
				} else {
					v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v158 == int32(0) {
					} else {
						v162 = F_malloc_usable_size(m, l0)
						mBase = m.M
						v165 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v162))
					}
				}
				F_dlfree(m, l0)
				mBase = m.M
			} else {
			}
			return v73 | v78
		}
	}
}
func F_findopt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v200 int32
	_ = v200
	var v209 int32
	_ = v209
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v289 int32
	_ = v289
	var v294 int32
	_ = v294
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v331 int32
	_ = v331
	v5 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(16)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	if v19 == v5 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v16 + int32(16)
	return v331
L2:
	;
	v331 = v5
	goto L1
L3:
	;
	goto L4
L4:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18539797, 0, 1))))
	if l1 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	v331 = int32(1)
	goto L1
L6:
	;
	v294 = v18
	goto L90
L7:
	;
	v225 = v18
	v226 = v19
	goto L67
L8:
	;
	if v200 != int32(1) {
		v331 = v200
		goto L1
	} else {
		goto L64
	}
L9:
	;
	if v23 == int32(0) {
		goto L6
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	if v23 == int32(0) {
		goto L7
	} else {
		goto L29
	}
L12:
	;
	v32 = v18
	v34 = v5
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v32
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	if v43 == int32(0) {
		goto L5
	} else {
		goto L15
	}
L14:
	;
	v200 = v81
	goto L8
L15:
	;
	if v34 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v83 = v32 + int32(72)
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	if v84 != 0 {
		v32 = v83
		v34 = v81
		goto L13
	} else {
		goto L28
	}
L17:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))))
	if v50 == int32(0) {
		v73 = v49
		v74 = v50
		goto L21
	} else {
		goto L22
	}
L18:
	;
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v42
	v81 = int32(1)
	goto L16
L20:
	;
	v81 = v34 + base.B2i32(v74-v73 != int32(0))
	goto L16
L21:
	;
	goto L20
L22:
	;
	if v49 != v50 {
		v73 = v49
		v74 = v50
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v54 = int32(1)
	v58 = v46 + v54
	v59 = v42 + v54
	goto L24
L24:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
	if v63 == int32(0) {
		v73 = v62
		v74 = v63
		goto L21
	} else {
		goto L26
	}
L25:
	;
	v73 = v62
	v74 = v63
	goto L21
L26:
	;
	v66 = int32(1)
	if v62 == v63 {
		v58 = v58 + v66
		v59 = v59 + v66
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	goto L14
L29:
	;
	v91 = v18
	v92 = v19
	v93 = v5
	goto L30
L30:
	;
	v104 = l0
	v105 = v92
	v112 = l1
	goto L33
L31:
	;
	v200 = v189
	goto L8
L32:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 72, 4)))
	if v193 != 0 {
		v91 = v91 + int32(72)
		v92 = v193
		v93 = v189
		goto L30
	} else {
		goto L63
	}
L33:
	;
	v113 = int32(95)
	v115 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
	if v115 != int32(45) {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v91
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+l1)), 0, 1))))
	if v147 == int32(0) {
		goto L5
	} else {
		goto L51
	}
L35:
	;
	if base.Ui32(v115-int32(65)) < base.Ui32(int32(26)) {
		goto L39
	} else {
		goto L40
	}
L36:
	;
	v125 = v113
	goto L37
L37:
	;
	v126 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 1))))
	if v126 != int32(45) {
		goto L42
	} else {
		goto L43
	}
L38:
	;
	v125 = v124
	goto L37
L39:
	;
	v124 = v115 | int32(32)
	goto L41
L40:
	;
	v124 = v115
	goto L41
L41:
	;
	goto L38
L42:
	;
	if base.Ui32(v126-int32(65)) < base.Ui32(int32(26)) {
		goto L46
	} else {
		goto L47
	}
L43:
	;
	v136 = v113
	goto L44
L44:
	;
	if v136 != v125 {
		v189 = v93
		goto L32
	} else {
		goto L49
	}
L45:
	;
	v136 = v135
	goto L44
L46:
	;
	v135 = v126 | int32(32)
	goto L48
L47:
	;
	v135 = v126
	goto L48
L48:
	;
	goto L45
L49:
	;
	v138 = int32(1)
	v143 = v112 - v138
	if v143 != 0 {
		v104 = v104 + v138
		v105 = v105 + v138
		v112 = v143
		goto L33
	} else {
		goto L50
	}
L50:
	;
	goto L34
L51:
	;
	if v93 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v145
	v189 = int32(1)
	goto L32
L53:
	;
	goto L54
L54:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 1))))
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
	if v158 == int32(0) {
		v181 = v157
		v182 = v158
		goto L56
	} else {
		goto L57
	}
L55:
	;
	v189 = v93 + base.B2i32(v182-v181 != int32(0))
	goto L32
L56:
	;
	goto L55
L57:
	;
	if v157 != v158 {
		v181 = v157
		v182 = v158
		goto L56
	} else {
		goto L58
	}
L58:
	;
	v162 = int32(1)
	v166 = v154 + v162
	v167 = v145 + v162
	goto L59
L59:
	;
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))))
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 1))))
	if v171 == int32(0) {
		v181 = v170
		v182 = v171
		goto L56
	} else {
		goto L61
	}
L60:
	;
	v181 = v170
	v182 = v171
	goto L56
L61:
	;
	v174 = int32(1)
	if v170 == v171 {
		v166 = v166 + v174
		v167 = v167 + v174
		goto L59
	} else {
		goto L62
	}
L62:
	;
	goto L60
L63:
	;
	goto L31
L64:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v209
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18539780, 0, 4)))
	m.T0[v216].(func(*base.Module, int32, int32, int32))(m, int32(2), int32(8855131), v16)
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	return int32(0)
L66:
	;
	goto L5
L67:
	;
	v238 = l0
	v239 = v226
	v246 = l1
	goto L70
L68:
	;
	v331 = v5
	goto L1
L69:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 72, 4)))
	if v289 != 0 {
		v225 = v225 + int32(72)
		v226 = v289
		goto L67
	} else {
		goto L89
	}
L70:
	;
	v247 = int32(95)
	v249 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 1))))
	if v249 != int32(45) {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v225
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4)))
	v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279+l1)), 0, 1))))
	if v281 == int32(0) {
		goto L5
	} else {
		goto L88
	}
L72:
	;
	if base.Ui32(v249-int32(65)) < base.Ui32(int32(26)) {
		goto L76
	} else {
		goto L77
	}
L73:
	;
	v259 = v247
	goto L74
L74:
	;
	v260 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 1))))
	if v260 != int32(45) {
		goto L79
	} else {
		goto L80
	}
L75:
	;
	v259 = v258
	goto L74
L76:
	;
	v258 = v249 | int32(32)
	goto L78
L77:
	;
	v258 = v249
	goto L78
L78:
	;
	goto L75
L79:
	;
	if base.Ui32(v260-int32(65)) < base.Ui32(int32(26)) {
		goto L83
	} else {
		goto L84
	}
L80:
	;
	v270 = v247
	goto L81
L81:
	;
	if v270 != v259 {
		goto L69
	} else {
		goto L86
	}
L82:
	;
	v270 = v269
	goto L81
L83:
	;
	v269 = v260 | int32(32)
	goto L85
L84:
	;
	v269 = v260
	goto L85
L85:
	;
	goto L82
L86:
	;
	v272 = int32(1)
	v277 = v246 - v272
	if v277 != 0 {
		v238 = v238 + v272
		v239 = v239 + v272
		v246 = v277
		goto L70
	} else {
		goto L87
	}
L87:
	;
	goto L71
L88:
	;
	goto L69
L89:
	;
	goto L68
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v294
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 4)))
	v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 1))))
	if v305 == int32(0) {
		goto L5
	} else {
		goto L92
	}
L91:
	;
	v331 = v5
	goto L1
L92:
	;
	v309 = v294 + int32(72)
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 4)))
	if v310 != 0 {
		v294 = v309
		goto L90
	} else {
		goto L93
	}
L93:
	;
	goto L91
}
func F_fn_same(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	v4 = m.G0
	v6 = v4 - int32(528)
	m.G0 = v6
	v9 = v6 + int32(16)
	v22 = l1 - int32(1)
	v24 = l1
	goto L3
L1:
	;
	v52 = v31 + l1
	v56 = F_strlen(m, v52)
	mBase = m.M
	v63 = v56 + int32(1)
	goto L21
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(12))), 0, 4))) = v49 - v9
	goto L1
L3:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	if v25 != int32(47) {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	if v39 == int32(47) {
		goto L16
	} else {
		goto L17
	}
L5:
	;
	goto L4
L6:
	;
	v22 = v40
	v24 = v24 + int32(1)
	goto L3
L7:
	;
	if v25 != 0 {
		v40 = v22
		goto L6
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v40 = v24
	goto L6
L10:
	;
	v28 = int32(510)
	v31 = v22 - l1 + int32(1)
	if v28 <= v31 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v34 = v28
	goto L13
L12:
	;
	v34 = v31
	goto L13
L13:
	;
	v35 = F_strmake(m, v9, l1, v34)
	mBase = m.M
	if v35 == v9 {
		v49 = v9
		goto L2
	} else {
		goto L14
	}
L14:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35-int32(1))), 0, 1))))
	if v39 != 0 {
		goto L5
	} else {
		goto L15
	}
L15:
	;
	v49 = v35
	goto L2
L16:
	;
	v49 = v35
	goto L2
L17:
	;
	goto L18
L18:
	;
	v45 = int32(47)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 2))) = uint16(v45)
	v49 = v35 + int32(1)
	goto L2
L19:
	;
	if v75 != 0 {
		goto L25
	} else {
		goto L26
	}
L20:
	;
	goto L19
L21:
	;
	v65 = int32(0)
	if v63 == v65 {
		v75 = v65
		goto L20
	} else {
		goto L23
	}
L22:
	;
	v75 = v70
	goto L20
L23:
	;
	v69 = v63 - int32(1)
	v70 = v69 + v52
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))))
	if v71 != int32(46) {
		v63 = v69
		goto L21
	} else {
		goto L24
	}
L24:
	;
	goto L22
L25:
	;
	v77 = v75
	goto L27
L26:
	;
	v77 = int32(8951523)
	goto L27
L27:
	;
	v79 = F_fn_format(m, l0, l0, v9, v77, int32(1))
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	return int32(0)
L29:
	;
	m.G0 = v6 + int32(528)
	return v79
}
func F_freeSafe(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if int32(0) < v4 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v10 = v4 + int32(1)
	goto L4
L2:
	;
	goto L3
L3:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v24 != 0 {
		goto L9
	} else {
		goto L10
	}
L4:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v13
	F_wolfSSL_Free(m, v12)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	return
L7:
	;
	v17 = int32(1)
	v18 = v10 - v17
	if base.Ui32(v17) < base.Ui32(v18) {
		v10 = v18
		goto L4
	} else {
		goto L8
	}
L8:
	;
	goto L5
L9:
	;
	F_wolfSSL_Free(m, v24)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L6
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	F_wolfSSL_Free(m, l0)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L6
	} else {
		goto L13
	}
L12:
	;
	goto L11
L13:
	;
	return
}
func F_free_full_pages(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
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
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v183 int32
	_ = v183
	var v190 int64
	_ = v190
	var v193 int64
	_ = v193
	var v196 int64
	_ = v196
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v216 int32
	_ = v216
	var v236 int32
	_ = v236
	var v244 int32
	_ = v244
	v13 = m.G0
	v15 = v13 + int32(-64)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1543, 1))))
	if v19 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v15 - int32(-64)
	return v244
L2:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v24 = v13 + int32(-4) - v23
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4)))
	v27 = v25 * int32(7)
	if base.Ui32(v24) <= base.Ui32(v27+int32(32768)) {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	v151 = v17
	goto L4
L4:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4)))
	if v161 != 0 {
		goto L52
	} else {
		goto L53
	}
L5:
	;
	if v56 != 0 {
		goto L15
	} else {
		goto L16
	}
L6:
	;
	v45 = F_my_malloc(m, v27, int32(65552))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	if base.B2i32(base.Ui32(v24) <= base.Ui32(v27+int32(65536)))&base.B2i32(base.Ui32(int32(4097)) <= base.Ui32(v27)) != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v41 = v15 - (v27+int32(15))&int32(-16)
	m.G0 = v41
	v55 = v27
	v56 = v25
	v57 = v41
	v58 = int32(1)
	goto L5
L9:
	;
	return int32(0)
L10:
	;
	if v45 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v244 = int32(1)
	goto L1
L12:
	;
	goto L13
L13:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4)))
	v55 = v52 * int32(7)
	v56 = v52
	v57 = v45
	v58 = int32(0)
	goto L5
L14:
	;
	v118 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4))) = v118
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4))) = v57
	v121 = v101 - v57
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4))) = v121
	v124 = base.I32_div_u_s(v121, int32(7))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 58, 2))) = uint16(v124)
	v127 = v13 + int32(-8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = v127
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v141 = F_translog_write_record(m, v13+int32(-56), int32(8), v132, l0, v121+v118, v118, v13+int32(-48), v127, int32(0))
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L9
	} else {
		goto L43
	}
L15:
	;
	v63 = v17
	v64 = int32(0)
	v65 = v57
	v67 = v17
	goto L18
L16:
	;
	goto L17
L17:
	;
	v115 = int32(0)
	if v58 != 0 {
		v244 = v115
		goto L1
	} else {
		goto L41
	}
L18:
	;
	v75 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(5))), 0, 2))))
	if v75 < int32(0) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	if v91 != 0 {
		goto L34
	} else {
		goto L35
	}
L20:
	;
	v92 = int32(7)
	v93 = v67 + v92
	v95 = v63 + v92
	if base.Ui32(v95) < base.Ui32(v17+v55) {
		v63 = v95
		v64 = v91
		v65 = v89
		v67 = v93
		goto L18
	} else {
		goto L33
	}
L21:
	;
	if v64 != 0 {
		goto L27
	} else {
		goto L28
	}
L22:
	;
	if v75&int32(-16385) == int32(0) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	if v64 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v82 = v64
	goto L26
L25:
	;
	v82 = v63
	goto L26
L26:
	;
	v89 = v65
	v91 = v82
	goto L20
L27:
	;
	v83 = v67 - v64
	if v83 != 0 {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	v86 = v65
	goto L29
L29:
	;
	v89 = v86
	v91 = int32(0)
	goto L20
L30:
	;
	base.MemoryCopy(m, v65, v64, v83)
	goto L32
L31:
	;
	goto L32
L32:
	;
	v86 = v65 + v83
	goto L29
L33:
	;
	goto L19
L34:
	;
	v97 = v93 - v91
	if v97 != 0 {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	v101 = v89
	goto L36
L36:
	;
	if v101 != v57 {
		goto L14
	} else {
		goto L40
	}
L37:
	;
	base.MemoryCopy(m, v89, v91, v97)
	goto L39
L38:
	;
	goto L39
L39:
	;
	v101 = v97 + v89
	goto L36
L40:
	;
	goto L17
L41:
	;
	F_my_free(m, v57)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L9
	} else {
		goto L42
	}
L42:
	;
	v244 = v115
	goto L1
L43:
	;
	if v58 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	F_my_free(m, v57)
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L9
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	if v141 != 0 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	goto L46
L48:
	;
	v244 = int32(1)
	goto L1
L49:
	;
	goto L50
L50:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v151 = v148
	goto L4
L51:
	;
	v244 = v236
	goto L1
L52:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v166 = v164 + int32(1920)
	v171 = v151
	v176 = v161
	goto L55
L53:
	;
	goto L54
L54:
	;
	v236 = int32(0)
	goto L51
L55:
	;
	v183 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171+int32(5))), 0, 2))))
	if v183 < int32(0) {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	goto L54
L57:
	;
	v216 = v176 - int32(1)
	if v216 != 0 {
		v171 = v171 + int32(7)
		v176 = v216
		goto L55
	} else {
		goto L64
	}
L58:
	;
	v190 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))))
	v193 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171+int32(4))), 0, 1))))
	v196 = v190 | v193<<(uint(int64(32))%64)
	if base.B2i32(v183&int32(-16385) == int32(0))&base.B2i32(v196 == int64(0)) != 0 {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	v200 = int32(1)
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v203 = v183 & int32(49151)
	v204 = F_pagecache_delete_pages(m, v201, l0+int32(768), v196, v203)
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L9
	} else {
		goto L60
	}
L60:
	;
	if v204 != 0 {
		v236 = v200
		goto L51
	} else {
		goto L61
	}
L61:
	;
	v206 = F___pthread_mutex_lock(m, v166)
	mBase = m.M
	v207 = F__ma_bitmap_reset_full_page_bits(m, l0, v164+int32(1824), v196, v203)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L9
	} else {
		goto L62
	}
L62:
	;
	v209 = F___pthread_mutex_unlock(m, v166)
	mBase = m.M
	if v207 != 0 {
		v236 = v200
		goto L51
	} else {
		goto L63
	}
L63:
	;
	goto L57
L64:
	;
	goto L56
}
func F_freeze_size(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v7&int32(256) != 0 {
		return
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v10 == int32(0) {
			return
		} else {
			v13 = int32(1)
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if base.Ui32(v14) <= base.Ui32(v13) {
				v17 = v13
			} else {
				v17 = v14
			}
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			if base.Ui32(v18) <= base.Ui32(v17) {
				return
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v25 = F_my_realloc(m, v10, v21*v17, v7|int32(16))
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v17
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v25
					return
				}
			}
		}
	}
}
