package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_GetHandshakeHeader(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v10 = v8 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v10
	if base.Ui32(v10) <= base.Ui32(l5) {
		v14 = v8 + l1
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v15)
		v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 3, 1))))
		v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2, 1))))
		v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v17 | (v18<<(uint(int32(8))%32) | v21<<(uint(int32(16))%32))
		v29 = int32(0)
	} else {
		v29 = int32(-132)
	}
	return v29
}
func F_GetSet_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v187 int32
	_ = v187
	var v202 int32
	_ = v202
	v6 = int32(0)
	v15 = int32(-140)
	if l0 == v6 {
		v202 = v15
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v20 = v18 + int32(1)
		if base.Ui32(l3) < base.Ui32(v20) {
			v202 = v15
		} else {
			v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v18)), 0, 1))))
			if v23 != int32(49) {
				v202 = v15
			} else {
				v27 = v18 + int32(2)
				if base.Ui32(l3) < base.Ui32(v27) {
					v202 = v15
				} else {
					v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v20)), 0, 1))))
					v31 = base.I32_extend8_s(v30)
					if int32(0) <= v31 {
						v175 = v30
						v177 = v27
						if base.Ui32(l3) < base.Ui32(v175+v177) {
							v187 = l4
						} else {
							v187 = int32(0)
						}
						if v187 != 0 {
							v202 = v15
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v175
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v177
							v202 = v175
						}
					} else {
						v35 = v30 & int32(127)
						if v31 != int32(-128) {
							if v35 == int32(1) {
								v54 = v18 + int32(3)
								if base.Ui32(l3) < base.Ui32(v54) {
									v202 = v15
								} else {
									v56 = int32(128)
									v57 = v54
									v58 = int32(3)
									v59 = v30 & v58
									if base.Ui32(v58) <= base.Ui32(v35-int32(1)) {
										v66 = v30 & int32(124)
										v69 = v18 + v66 + int32(2)
										v75 = v66
										for {
											v85 = v75 - int32(4)
											if v85 != 0 {
												v75 = v85
												continue
											} else {
												break
											}
											break
										}
										v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v69-int32(4))), 0, 4)))
										v95 = int32(8)
										v99 = int32(base.Ui32((v89^base.I32_rotr(v89, int32(16)))&int32(-16711936))>>(uint(v95)%32)) ^ base.I32_rotr(v89, v95)
										if v59 == int32(0) {
											v144 = v99
										} else {
											v107 = v99
											v109 = v69
											v117 = l0 + v109
											v122 = v107
											v128 = v59
											for {
												v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
												v134 = v131 | v122<<(uint(int32(8))%32)
												v135 = int32(1)
												v138 = v128 - v135
												if v138 != 0 {
													v117 = v117 + v135
													v122 = v134
													v128 = v138
													continue
												} else {
													break
												}
												break
											}
											v144 = v134
										}
									} else {
										v107 = int32(0)
										v109 = v27
										v117 = l0 + v109
										v122 = v107
										v128 = v59
										for {
											v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
											v134 = v131 | v122<<(uint(int32(8))%32)
											v135 = int32(1)
											v138 = v128 - v135
											if v138 != 0 {
												v117 = v117 + v135
												v122 = v134
												v128 = v138
												continue
											} else {
												break
											}
											break
										}
										v144 = v134
									}
									v158 = v144
									v160 = v57
									v163 = v56
									if v158 < int32(0) {
										v202 = v15
									} else {
										if base.Ui32(v158) < base.Ui32(v163) {
											v202 = v15
										} else {
											v175 = v158
											v177 = v160
											if base.Ui32(l3) < base.Ui32(v175+v177) {
												v187 = l4
											} else {
												v187 = int32(0)
											}
											if v187 != 0 {
												v202 = v15
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v175
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v177
												v202 = v175
											}
										}
									}
								}
							} else {
								if base.Ui32(int32(4)) < base.Ui32(v35) {
									v202 = v15
								} else {
									v48 = int32(1) << (uint(v35<<(uint(int32(3))%32)-int32(8)) % 32)
									v49 = v27 + v35
									if base.Ui32(l3) < base.Ui32(v49) {
										v202 = v15
									} else {
										if v35 != 0 {
											v56 = v48
											v57 = v49
											v58 = int32(3)
											v59 = v30 & v58
											if base.Ui32(v58) <= base.Ui32(v35-int32(1)) {
												v66 = v30 & int32(124)
												v69 = v18 + v66 + int32(2)
												v75 = v66
												for {
													v85 = v75 - int32(4)
													if v85 != 0 {
														v75 = v85
														continue
													} else {
														break
													}
													break
												}
												v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v69-int32(4))), 0, 4)))
												v95 = int32(8)
												v99 = int32(base.Ui32((v89^base.I32_rotr(v89, int32(16)))&int32(-16711936))>>(uint(v95)%32)) ^ base.I32_rotr(v89, v95)
												if v59 == int32(0) {
													v144 = v99
												} else {
													v107 = v99
													v109 = v69
													v117 = l0 + v109
													v122 = v107
													v128 = v59
													for {
														v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
														v134 = v131 | v122<<(uint(int32(8))%32)
														v135 = int32(1)
														v138 = v128 - v135
														if v138 != 0 {
															v117 = v117 + v135
															v122 = v134
															v128 = v138
															continue
														} else {
															break
														}
														break
													}
													v144 = v134
												}
											} else {
												v107 = int32(0)
												v109 = v27
												v117 = l0 + v109
												v122 = v107
												v128 = v59
												for {
													v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
													v134 = v131 | v122<<(uint(int32(8))%32)
													v135 = int32(1)
													v138 = v128 - v135
													if v138 != 0 {
														v117 = v117 + v135
														v122 = v134
														v128 = v138
														continue
													} else {
														break
													}
													break
												}
												v144 = v134
											}
											v158 = v144
											v160 = v57
											v163 = v56
										} else {
											v158 = int32(0)
											v160 = v27
											v163 = v48
										}
										if v158 < int32(0) {
											v202 = v15
										} else {
											if base.Ui32(v158) < base.Ui32(v163) {
												v202 = v15
											} else {
												v175 = v158
												v177 = v160
												if base.Ui32(l3) < base.Ui32(v175+v177) {
													v187 = l4
												} else {
													v187 = int32(0)
												}
												if v187 != 0 {
													v202 = v15
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v175
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v177
													v202 = v175
												}
											}
										}
									}
								}
							}
						} else {
							v48 = v6
							v49 = v27 + v35
							if base.Ui32(l3) < base.Ui32(v49) {
								v202 = v15
							} else {
								if v35 != 0 {
									v56 = v48
									v57 = v49
									v58 = int32(3)
									v59 = v30 & v58
									if base.Ui32(v58) <= base.Ui32(v35-int32(1)) {
										v66 = v30 & int32(124)
										v69 = v18 + v66 + int32(2)
										v75 = v66
										for {
											v85 = v75 - int32(4)
											if v85 != 0 {
												v75 = v85
												continue
											} else {
												break
											}
											break
										}
										v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v69-int32(4))), 0, 4)))
										v95 = int32(8)
										v99 = int32(base.Ui32((v89^base.I32_rotr(v89, int32(16)))&int32(-16711936))>>(uint(v95)%32)) ^ base.I32_rotr(v89, v95)
										if v59 == int32(0) {
											v144 = v99
										} else {
											v107 = v99
											v109 = v69
											v117 = l0 + v109
											v122 = v107
											v128 = v59
											for {
												v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
												v134 = v131 | v122<<(uint(int32(8))%32)
												v135 = int32(1)
												v138 = v128 - v135
												if v138 != 0 {
													v117 = v117 + v135
													v122 = v134
													v128 = v138
													continue
												} else {
													break
												}
												break
											}
											v144 = v134
										}
									} else {
										v107 = int32(0)
										v109 = v27
										v117 = l0 + v109
										v122 = v107
										v128 = v59
										for {
											v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
											v134 = v131 | v122<<(uint(int32(8))%32)
											v135 = int32(1)
											v138 = v128 - v135
											if v138 != 0 {
												v117 = v117 + v135
												v122 = v134
												v128 = v138
												continue
											} else {
												break
											}
											break
										}
										v144 = v134
									}
									v158 = v144
									v160 = v57
									v163 = v56
								} else {
									v158 = int32(0)
									v160 = v27
									v163 = v48
								}
								if v158 < int32(0) {
									v202 = v15
								} else {
									if base.Ui32(v158) < base.Ui32(v163) {
										v202 = v15
									} else {
										v175 = v158
										v177 = v160
										if base.Ui32(l3) < base.Ui32(v175+v177) {
											v187 = l4
										} else {
											v187 = int32(0)
										}
										if v187 != 0 {
											v202 = v15
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v175
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v177
											v202 = v175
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
	return v202
}
func F_GetSigName(m *base.Module, l0 int32) int32 {
	var v43 int32
	_ = v43
	if l0 <= int32(1296794134) {
		if l0 == int32(826901015) {
			return int32(15939858)
		} else {
			if l0 == int32(1246462487) {
				return int32(15939907)
			} else {
				if l0 != int32(1280016919) {
					v43 = int32(15939920)
					return v43
				} else {
					return int32(15939881)
				}
			}
		}
	} else {
		switch l0 - int32(2025223206) {
		case 0:
			v43 = int32(15939664)
			return v43
		case 1:
			return int32(15939696)
		case 2:
			return int32(15939848)
		case 3:
			return int32(15939760)
		case 4, 5, 7:
			v43 = int32(15939920)
			return v43
		case 6:
			return int32(15939728)
		case 8:
			return int32(15939792)
		case 9:
			return int32(15939824)
		default:
			if l0 == int32(1296794135) {
				return int32(15939894)
			} else {
				if l0 != int32(1330348567) {
					v43 = int32(15939920)
					return v43
				} else {
					return int32(15939868)
				}
			}
		}
	}
}
func F_ge_select(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h, __sv25, __sv25__h, __sv26, __sv26__h, __sv27, __sv27__h, __sv28, __sv28__h, __sv29, __sv29__h, __sv30, __sv30__h, __sv31, __sv31__h, __sv32, __sv32__h, __sv33, __sv33__h, __sv34, __sv34__h, __sv35, __sv35__h, __sv36, __sv36__h, __sv37, __sv37__h, __sv38, __sv38__h, __sv39, __sv39__h, __sv40, __sv40__h, __sv41, __sv41__h, __sv42, __sv42__h, __sv43, __sv43__h, __sv44, __sv44__h, __sv45, __sv45__h, __sv46, __sv46__h, __sv47, __sv47__h, __sv48, __sv48__h, __sv49, __sv49__h, __sv50, __sv50__h, __sv51, __sv51__h, __sv52, __sv52__h, __sv53, __sv53__h, __sv54, __sv54__h, __sv55, __sv55__h, __sv56, __sv56__h, __sv57, __sv57__h, __sv58, __sv58__h, __sv59, __sv59__h, __sv60, __sv60__h, __sv61, __sv61__h, __sv62, __sv62__h, __sv63, __sv63__h, __sv64, __sv64__h, __sv65, __sv65__h, __sv66, __sv66__h, __sv67, __sv67__h, __sv68, __sv68__h, __sv69, __sv69__h, __sv70, __sv70__h, __sv71, __sv71__h, __sv72, __sv72__h, __sv73, __sv73__h, __sv74, __sv74__h, __sv75, __sv75__h, __sv76, __sv76__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h, __sv25, __sv25__h, __sv26, __sv26__h, __sv27, __sv27__h, __sv28, __sv28__h, __sv29, __sv29__h, __sv30, __sv30__h, __sv31, __sv31__h, __sv32, __sv32__h, __sv33, __sv33__h, __sv34, __sv34__h, __sv35, __sv35__h, __sv36, __sv36__h, __sv37, __sv37__h, __sv38, __sv38__h, __sv39, __sv39__h, __sv40, __sv40__h, __sv41, __sv41__h, __sv42, __sv42__h, __sv43, __sv43__h, __sv44, __sv44__h, __sv45, __sv45__h, __sv46, __sv46__h, __sv47, __sv47__h, __sv48, __sv48__h, __sv49, __sv49__h, __sv50, __sv50__h, __sv51, __sv51__h, __sv52, __sv52__h, __sv53, __sv53__h, __sv54, __sv54__h, __sv55, __sv55__h, __sv56, __sv56__h, __sv57, __sv57__h, __sv58, __sv58__h, __sv59, __sv59__h, __sv60, __sv60__h, __sv61, __sv61__h, __sv62, __sv62__h, __sv63, __sv63__h, __sv64, __sv64__h, __sv65, __sv65__h, __sv66, __sv66__h, __sv67, __sv67__h, __sv68, __sv68__h, __sv69, __sv69__h, __sv70, __sv70__h, __sv71, __sv71__h, __sv72, __sv72__h, __sv73, __sv73__h, __sv74, __sv74__h, __sv75, __sv75__h, __sv76, __sv76__h
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v24 int32
	_ = v24
	var v25, v25__h uint64
	_, _ = v25, v25__h
	var v36 int32
	_ = v36
	var v37, v37__h uint64
	_, _ = v37, v37__h
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v67 int64
	_ = v67
	var v68 int32
	_ = v68
	var v69, v69__h uint64
	_, _ = v69, v69__h
	var v70 int32
	_ = v70
	var v71, v71__h uint64
	_, _ = v71, v71__h
	var v73, v73__h uint64
	_, _ = v73, v73__h
	var v76, v76__h uint64
	_, _ = v76, v76__h
	var v77, v77__h uint64
	_, _ = v77, v77__h
	var v81, v81__h uint64
	_, _ = v81, v81__h
	var v82, v82__h uint64
	_, _ = v82, v82__h
	var v85 int64
	_ = v85
	var v95 int32
	_ = v95
	var v100 int64
	_ = v100
	var v101 int32
	_ = v101
	var v102, v102__h uint64
	_, _ = v102, v102__h
	var v103 int32
	_ = v103
	var v104, v104__h uint64
	_, _ = v104, v104__h
	var v106, v106__h uint64
	_, _ = v106, v106__h
	var v109, v109__h uint64
	_, _ = v109, v109__h
	var v110, v110__h uint64
	_, _ = v110, v110__h
	var v114, v114__h uint64
	_, _ = v114, v114__h
	var v115, v115__h uint64
	_, _ = v115, v115__h
	var v118 int64
	_ = v118
	var v128 int32
	_ = v128
	var v133 int64
	_ = v133
	var v134 int32
	_ = v134
	var v135, v135__h uint64
	_, _ = v135, v135__h
	var v136 int32
	_ = v136
	var v137, v137__h uint64
	_, _ = v137, v137__h
	var v139, v139__h uint64
	_, _ = v139, v139__h
	var v142, v142__h uint64
	_, _ = v142, v142__h
	var v143, v143__h uint64
	_, _ = v143, v143__h
	var v147, v147__h uint64
	_, _ = v147, v147__h
	var v148, v148__h uint64
	_, _ = v148, v148__h
	var v151 int64
	_ = v151
	var v161 int32
	_ = v161
	var v169 int32
	_ = v169
	var v174 int64
	_ = v174
	var v175 int32
	_ = v175
	var v176, v176__h uint64
	_, _ = v176, v176__h
	var v177 int32
	_ = v177
	var v178, v178__h uint64
	_, _ = v178, v178__h
	var v180, v180__h uint64
	_, _ = v180, v180__h
	var v183, v183__h uint64
	_, _ = v183, v183__h
	var v184, v184__h uint64
	_, _ = v184, v184__h
	var v188, v188__h uint64
	_, _ = v188, v188__h
	var v189, v189__h uint64
	_, _ = v189, v189__h
	var v192 int64
	_ = v192
	var v202 int32
	_ = v202
	var v207 int64
	_ = v207
	var v208 int32
	_ = v208
	var v209, v209__h uint64
	_, _ = v209, v209__h
	var v210 int32
	_ = v210
	var v211, v211__h uint64
	_, _ = v211, v211__h
	var v213, v213__h uint64
	_, _ = v213, v213__h
	var v216, v216__h uint64
	_, _ = v216, v216__h
	var v217, v217__h uint64
	_, _ = v217, v217__h
	var v221, v221__h uint64
	_, _ = v221, v221__h
	var v222, v222__h uint64
	_, _ = v222, v222__h
	var v225 int64
	_ = v225
	var v235 int32
	_ = v235
	var v240 int64
	_ = v240
	var v241 int32
	_ = v241
	var v242, v242__h uint64
	_, _ = v242, v242__h
	var v243 int32
	_ = v243
	var v244, v244__h uint64
	_, _ = v244, v244__h
	var v246, v246__h uint64
	_, _ = v246, v246__h
	var v249, v249__h uint64
	_, _ = v249, v249__h
	var v250, v250__h uint64
	_, _ = v250, v250__h
	var v254, v254__h uint64
	_, _ = v254, v254__h
	var v255, v255__h uint64
	_, _ = v255, v255__h
	var v258 int64
	_ = v258
	var v268 int32
	_ = v268
	var v276 int32
	_ = v276
	var v281 int64
	_ = v281
	var v282 int32
	_ = v282
	var v283, v283__h uint64
	_, _ = v283, v283__h
	var v284 int32
	_ = v284
	var v285, v285__h uint64
	_, _ = v285, v285__h
	var v287, v287__h uint64
	_, _ = v287, v287__h
	var v290, v290__h uint64
	_, _ = v290, v290__h
	var v291, v291__h uint64
	_, _ = v291, v291__h
	var v295, v295__h uint64
	_, _ = v295, v295__h
	var v296, v296__h uint64
	_, _ = v296, v296__h
	var v299 int64
	_ = v299
	var v309 int32
	_ = v309
	var v314 int64
	_ = v314
	var v315 int32
	_ = v315
	var v316, v316__h uint64
	_, _ = v316, v316__h
	var v317 int32
	_ = v317
	var v318, v318__h uint64
	_, _ = v318, v318__h
	var v320, v320__h uint64
	_, _ = v320, v320__h
	var v323, v323__h uint64
	_, _ = v323, v323__h
	var v324, v324__h uint64
	_, _ = v324, v324__h
	var v328, v328__h uint64
	_, _ = v328, v328__h
	var v329, v329__h uint64
	_, _ = v329, v329__h
	var v332 int64
	_ = v332
	var v342 int32
	_ = v342
	var v347 int64
	_ = v347
	var v348 int32
	_ = v348
	var v349, v349__h uint64
	_, _ = v349, v349__h
	var v350 int32
	_ = v350
	var v351, v351__h uint64
	_, _ = v351, v351__h
	var v353, v353__h uint64
	_, _ = v353, v353__h
	var v356, v356__h uint64
	_, _ = v356, v356__h
	var v357, v357__h uint64
	_, _ = v357, v357__h
	var v361, v361__h uint64
	_, _ = v361, v361__h
	var v362, v362__h uint64
	_, _ = v362, v362__h
	var v365 int64
	_ = v365
	var v375 int32
	_ = v375
	var v383 int32
	_ = v383
	var v388 int64
	_ = v388
	var v389 int32
	_ = v389
	var v390, v390__h uint64
	_, _ = v390, v390__h
	var v391 int32
	_ = v391
	var v392, v392__h uint64
	_, _ = v392, v392__h
	var v394, v394__h uint64
	_, _ = v394, v394__h
	var v397, v397__h uint64
	_, _ = v397, v397__h
	var v398, v398__h uint64
	_, _ = v398, v398__h
	var v402, v402__h uint64
	_, _ = v402, v402__h
	var v403, v403__h uint64
	_, _ = v403, v403__h
	var v406 int64
	_ = v406
	var v416 int32
	_ = v416
	var v421 int64
	_ = v421
	var v422 int32
	_ = v422
	var v423, v423__h uint64
	_, _ = v423, v423__h
	var v424 int32
	_ = v424
	var v425, v425__h uint64
	_, _ = v425, v425__h
	var v427, v427__h uint64
	_, _ = v427, v427__h
	var v430, v430__h uint64
	_, _ = v430, v430__h
	var v431, v431__h uint64
	_, _ = v431, v431__h
	var v435, v435__h uint64
	_, _ = v435, v435__h
	var v436, v436__h uint64
	_, _ = v436, v436__h
	var v439 int64
	_ = v439
	var v449 int32
	_ = v449
	var v454 int64
	_ = v454
	var v455 int32
	_ = v455
	var v456, v456__h uint64
	_, _ = v456, v456__h
	var v457 int32
	_ = v457
	var v458, v458__h uint64
	_, _ = v458, v458__h
	var v460, v460__h uint64
	_, _ = v460, v460__h
	var v463, v463__h uint64
	_, _ = v463, v463__h
	var v464, v464__h uint64
	_, _ = v464, v464__h
	var v468, v468__h uint64
	_, _ = v468, v468__h
	var v469, v469__h uint64
	_, _ = v469, v469__h
	var v472 int64
	_ = v472
	var v482 int32
	_ = v482
	var v490 int32
	_ = v490
	var v495 int64
	_ = v495
	var v496 int32
	_ = v496
	var v497, v497__h uint64
	_, _ = v497, v497__h
	var v498 int32
	_ = v498
	var v499, v499__h uint64
	_, _ = v499, v499__h
	var v501, v501__h uint64
	_, _ = v501, v501__h
	var v504, v504__h uint64
	_, _ = v504, v504__h
	var v505, v505__h uint64
	_, _ = v505, v505__h
	var v509, v509__h uint64
	_, _ = v509, v509__h
	var v510, v510__h uint64
	_, _ = v510, v510__h
	var v513 int64
	_ = v513
	var v523 int32
	_ = v523
	var v528 int64
	_ = v528
	var v529 int32
	_ = v529
	var v530, v530__h uint64
	_, _ = v530, v530__h
	var v531 int32
	_ = v531
	var v532, v532__h uint64
	_, _ = v532, v532__h
	var v534, v534__h uint64
	_, _ = v534, v534__h
	var v537, v537__h uint64
	_, _ = v537, v537__h
	var v538, v538__h uint64
	_, _ = v538, v538__h
	var v542, v542__h uint64
	_, _ = v542, v542__h
	var v543, v543__h uint64
	_, _ = v543, v543__h
	var v546 int64
	_ = v546
	var v556 int32
	_ = v556
	var v561 int64
	_ = v561
	var v562 int32
	_ = v562
	var v563, v563__h uint64
	_, _ = v563, v563__h
	var v564 int32
	_ = v564
	var v565, v565__h uint64
	_, _ = v565, v565__h
	var v567, v567__h uint64
	_, _ = v567, v567__h
	var v570, v570__h uint64
	_, _ = v570, v570__h
	var v571, v571__h uint64
	_, _ = v571, v571__h
	var v575, v575__h uint64
	_, _ = v575, v575__h
	var v576, v576__h uint64
	_, _ = v576, v576__h
	var v579 int64
	_ = v579
	var v589 int32
	_ = v589
	var v597 int32
	_ = v597
	var v602 int64
	_ = v602
	var v603 int32
	_ = v603
	var v604, v604__h uint64
	_, _ = v604, v604__h
	var v605 int32
	_ = v605
	var v606, v606__h uint64
	_, _ = v606, v606__h
	var v608, v608__h uint64
	_, _ = v608, v608__h
	var v611, v611__h uint64
	_, _ = v611, v611__h
	var v612, v612__h uint64
	_, _ = v612, v612__h
	var v616, v616__h uint64
	_, _ = v616, v616__h
	var v617, v617__h uint64
	_, _ = v617, v617__h
	var v620 int64
	_ = v620
	var v630 int32
	_ = v630
	var v635 int64
	_ = v635
	var v636 int32
	_ = v636
	var v637, v637__h uint64
	_, _ = v637, v637__h
	var v638 int32
	_ = v638
	var v639, v639__h uint64
	_, _ = v639, v639__h
	var v641, v641__h uint64
	_, _ = v641, v641__h
	var v644, v644__h uint64
	_, _ = v644, v644__h
	var v645, v645__h uint64
	_, _ = v645, v645__h
	var v649, v649__h uint64
	_, _ = v649, v649__h
	var v650, v650__h uint64
	_, _ = v650, v650__h
	var v653 int64
	_ = v653
	var v663 int32
	_ = v663
	var v668 int64
	_ = v668
	var v669 int32
	_ = v669
	var v670, v670__h uint64
	_, _ = v670, v670__h
	var v671 int32
	_ = v671
	var v672, v672__h uint64
	_, _ = v672, v672__h
	var v674, v674__h uint64
	_, _ = v674, v674__h
	var v677, v677__h uint64
	_, _ = v677, v677__h
	var v678, v678__h uint64
	_, _ = v678, v678__h
	var v682, v682__h uint64
	_, _ = v682, v682__h
	var v683, v683__h uint64
	_, _ = v683, v683__h
	var v686 int64
	_ = v686
	var v696 int32
	_ = v696
	var v704 int32
	_ = v704
	var v709 int64
	_ = v709
	var v710 int32
	_ = v710
	var v711, v711__h uint64
	_, _ = v711, v711__h
	var v712 int32
	_ = v712
	var v713, v713__h uint64
	_, _ = v713, v713__h
	var v715, v715__h uint64
	_, _ = v715, v715__h
	var v718, v718__h uint64
	_, _ = v718, v718__h
	var v719, v719__h uint64
	_, _ = v719, v719__h
	var v723, v723__h uint64
	_, _ = v723, v723__h
	var v724, v724__h uint64
	_, _ = v724, v724__h
	var v727 int64
	_ = v727
	var v737 int32
	_ = v737
	var v742 int64
	_ = v742
	var v743 int32
	_ = v743
	var v744, v744__h uint64
	_, _ = v744, v744__h
	var v745 int32
	_ = v745
	var v746, v746__h uint64
	_, _ = v746, v746__h
	var v748, v748__h uint64
	_, _ = v748, v748__h
	var v751, v751__h uint64
	_, _ = v751, v751__h
	var v752, v752__h uint64
	_, _ = v752, v752__h
	var v756, v756__h uint64
	_, _ = v756, v756__h
	var v757, v757__h uint64
	_, _ = v757, v757__h
	var v760 int64
	_ = v760
	var v770 int32
	_ = v770
	var v775 int64
	_ = v775
	var v776 int32
	_ = v776
	var v777, v777__h uint64
	_, _ = v777, v777__h
	var v778 int32
	_ = v778
	var v779, v779__h uint64
	_, _ = v779, v779__h
	var v781, v781__h uint64
	_, _ = v781, v781__h
	var v784, v784__h uint64
	_, _ = v784, v784__h
	var v785, v785__h uint64
	_, _ = v785, v785__h
	var v789, v789__h uint64
	_, _ = v789, v789__h
	var v790, v790__h uint64
	_, _ = v790, v790__h
	var v793 int64
	_ = v793
	var v803 int32
	_ = v803
	var v811 int32
	_ = v811
	var v816 int64
	_ = v816
	var v817 int32
	_ = v817
	var v818, v818__h uint64
	_, _ = v818, v818__h
	var v819 int32
	_ = v819
	var v820, v820__h uint64
	_, _ = v820, v820__h
	var v822, v822__h uint64
	_, _ = v822, v822__h
	var v825, v825__h uint64
	_, _ = v825, v825__h
	var v826, v826__h uint64
	_, _ = v826, v826__h
	var v830, v830__h uint64
	_, _ = v830, v830__h
	var v831, v831__h uint64
	_, _ = v831, v831__h
	var v834 int64
	_ = v834
	var v844 int32
	_ = v844
	var v849 int64
	_ = v849
	var v850 int32
	_ = v850
	var v851, v851__h uint64
	_, _ = v851, v851__h
	var v852 int32
	_ = v852
	var v853, v853__h uint64
	_, _ = v853, v853__h
	var v855, v855__h uint64
	_, _ = v855, v855__h
	var v858, v858__h uint64
	_, _ = v858, v858__h
	var v859, v859__h uint64
	_, _ = v859, v859__h
	var v863, v863__h uint64
	_, _ = v863, v863__h
	var v864, v864__h uint64
	_, _ = v864, v864__h
	var v867 int64
	_ = v867
	var v877 int32
	_ = v877
	var v882 int64
	_ = v882
	var v883 int32
	_ = v883
	var v884, v884__h uint64
	_, _ = v884, v884__h
	var v885 int32
	_ = v885
	var v886, v886__h uint64
	_, _ = v886, v886__h
	var v888, v888__h uint64
	_, _ = v888, v888__h
	var v891, v891__h uint64
	_, _ = v891, v891__h
	var v892, v892__h uint64
	_, _ = v892, v892__h
	var v896, v896__h uint64
	_, _ = v896, v896__h
	var v897, v897__h uint64
	_, _ = v897, v897__h
	var v900 int64
	_ = v900
	var v912 int32
	_ = v912
	var v914 int32
	_ = v914
	var v922 int32
	_ = v922
	var v923 int32
	_ = v923
	var v925, v925__h uint64
	_, _ = v925, v925__h
	var v926 int32
	_ = v926
	var v927, v927__h uint64
	_, _ = v927, v927__h
	var v929, v929__h uint64
	_, _ = v929, v929__h
	var v931 int32
	_ = v931
	var v932, v932__h uint64
	_, _ = v932, v932__h
	var v933, v933__h uint64
	_, _ = v933, v933__h
	var v937, v937__h uint64
	_, _ = v937, v937__h
	var v938, v938__h uint64
	_, _ = v938, v938__h
	var v941 int32
	_ = v941
	var v943 int32
	_ = v943
	var v946 int32
	_ = v946
	var v948 int32
	_ = v948
	var v955, v955__h uint64
	_, _ = v955, v955__h
	var v958, v958__h uint64
	_, _ = v958, v958__h
	var v962 int32
	_ = v962
	var v965 int32
	_ = v965
	var v966, v966__h uint64
	_, _ = v966, v966__h
	var v967 int32
	_ = v967
	var v968, v968__h uint64
	_, _ = v968, v968__h
	var v969 int32
	_ = v969
	var v970, v970__h uint64
	_, _ = v970, v970__h
	var v975, v975__h uint64
	_, _ = v975, v975__h
	var v978, v978__h uint64
	_, _ = v978, v978__h
	var v985 int64
	_ = v985
	var v986 int32
	_ = v986
	var v987, v987__h uint64
	_, _ = v987, v987__h
	var v988 int32
	_ = v988
	var v989, v989__h uint64
	_, _ = v989, v989__h
	var v991, v991__h uint64
	_, _ = v991, v991__h
	var v994, v994__h uint64
	_, _ = v994, v994__h
	var v995, v995__h uint64
	_, _ = v995, v995__h
	var v999, v999__h uint64
	_, _ = v999, v999__h
	var v1000, v1000__h uint64
	_, _ = v1000, v1000__h
	var v1003 int64
	_ = v1003
	v9 = m.G0
	v11 = v9 - int32(128)
	m.G0 = v11
	v13, v13__h = 0x0, 0x0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(1)
	base.Simd_p_v128_store(m, l0, int32(4), v13, v13__h)
	base.Simd_p_v128_store(m, l0, int32(20), v13, v13__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(0)
	v24 = l0 + int32(40)
	v25, v25__h = 0x0, 0x0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(1)
	base.Simd_p_v128_store(m, v24, int32(4), v25, v25__h)
	base.Simd_p_v128_store(m, v24, int32(20), v25, v25__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 36, 4))) = int32(0)
	v36 = l0 + int32(80)
	v37, v37__h = 0x0, 0x0
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 8))) = int64(0)
	base.Simd_p_v128_store(m, v36, int32(16), v37, v37__h)
	base.Simd_p_v128_store(m, v36, int32(0), v37, v37__h)
	v46 = l1 * int32(960)
	v48 = v46 + int32(15957712)
	v49 = int32(31)
	v52 = int32(1)
	v54 = l2 - l2&(l2>>(uint(v49)%32))<<(uint(v52)%32)
	v62 = int32(base.Ui32((v54^v52)&int32(255)-v52) >> (uint(v49) % 32))
	v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 32, 8)))
	v68 = int32(0)
	v70 = int32(16)
	v76, v76__h = base.Simd_p_fx55(m, v48, l0, v68-v62)
	v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
	__sv2, __sv2__h = base.Simd_p_i64x2_splat(v67 ^ v85)
	__sv3, __sv3__h = base.Simd_p_i64x2_splat(v85)
	__sv1, __sv1__h = base.Simd_p_fx56(m, __sv2, __sv2__h, v76, v76__h, __sv3, __sv3__h)
	base.Simd_p_v128_store64_lane(m, l0, int32(32), v68, __sv1, __sv1__h)
	v95 = v46 + int32(15957752)
	v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 32, 8)))
	v101 = int32(0)
	v103 = int32(16)
	v109, v109__h = base.Simd_p_fx55(m, v95, v24, v101-v62)
	v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 8)))
	__sv5, __sv5__h = base.Simd_p_i64x2_splat(v100 ^ v118)
	__sv6, __sv6__h = base.Simd_p_i64x2_splat(v118)
	__sv4, __sv4__h = base.Simd_p_fx56(m, __sv5, __sv5__h, v109, v109__h, __sv6, __sv6__h)
	base.Simd_p_v128_store64_lane(m, v24, int32(32), v101, __sv4, __sv4__h)
	v128 = v46 + int32(15957792)
	v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 32, 8)))
	v134 = int32(0)
	v136 = int32(16)
	v142, v142__h = base.Simd_p_fx55(m, v128, v36, v134-v62)
	v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 8)))
	__sv8, __sv8__h = base.Simd_p_i64x2_splat(v133 ^ v151)
	__sv9, __sv9__h = base.Simd_p_i64x2_splat(v151)
	__sv7, __sv7__h = base.Simd_p_fx56(m, __sv8, __sv8__h, v142, v142__h, __sv9, __sv9__h)
	base.Simd_p_v128_store64_lane(m, v36, int32(32), v134, __sv7, __sv7__h)
	v161 = v46 + int32(15957832)
	v169 = int32(base.Ui32((v54^int32(2))&int32(255)-int32(1)) >> (uint(int32(31)) % 32))
	v174 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 32, 8)))
	v175 = int32(0)
	v177 = int32(16)
	v183, v183__h = base.Simd_p_fx55(m, v161, l0, v175-v169)
	v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
	__sv11, __sv11__h = base.Simd_p_i64x2_splat(v174 ^ v192)
	__sv12, __sv12__h = base.Simd_p_i64x2_splat(v192)
	__sv10, __sv10__h = base.Simd_p_fx56(m, __sv11, __sv11__h, v183, v183__h, __sv12, __sv12__h)
	base.Simd_p_v128_store64_lane(m, l0, int32(32), v175, __sv10, __sv10__h)
	v202 = v46 + int32(15957872)
	v207 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 32, 8)))
	v208 = int32(0)
	v210 = int32(16)
	v216, v216__h = base.Simd_p_fx55(m, v202, v24, v208-v169)
	v225 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 8)))
	__sv14, __sv14__h = base.Simd_p_i64x2_splat(v207 ^ v225)
	__sv15, __sv15__h = base.Simd_p_i64x2_splat(v225)
	__sv13, __sv13__h = base.Simd_p_fx56(m, __sv14, __sv14__h, v216, v216__h, __sv15, __sv15__h)
	base.Simd_p_v128_store64_lane(m, v24, int32(32), v208, __sv13, __sv13__h)
	v235 = v46 + int32(15957912)
	v240 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 32, 8)))
	v241 = int32(0)
	v243 = int32(16)
	v249, v249__h = base.Simd_p_fx55(m, v235, v36, v241-v169)
	v258 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 8)))
	__sv17, __sv17__h = base.Simd_p_i64x2_splat(v240 ^ v258)
	__sv18, __sv18__h = base.Simd_p_i64x2_splat(v258)
	__sv16, __sv16__h = base.Simd_p_fx56(m, __sv17, __sv17__h, v249, v249__h, __sv18, __sv18__h)
	base.Simd_p_v128_store64_lane(m, v36, int32(32), v241, __sv16, __sv16__h)
	v268 = v46 + int32(15957952)
	v276 = int32(base.Ui32((v54^int32(3))&int32(255)-int32(1)) >> (uint(int32(31)) % 32))
	v281 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 32, 8)))
	v282 = int32(0)
	v284 = int32(16)
	v290, v290__h = base.Simd_p_fx55(m, v268, l0, v282-v276)
	v299 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
	__sv20, __sv20__h = base.Simd_p_i64x2_splat(v281 ^ v299)
	__sv21, __sv21__h = base.Simd_p_i64x2_splat(v299)
	__sv19, __sv19__h = base.Simd_p_fx56(m, __sv20, __sv20__h, v290, v290__h, __sv21, __sv21__h)
	base.Simd_p_v128_store64_lane(m, l0, int32(32), v282, __sv19, __sv19__h)
	v309 = v46 + int32(15957992)
	v314 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 32, 8)))
	v315 = int32(0)
	v317 = int32(16)
	v323, v323__h = base.Simd_p_fx55(m, v309, v24, v315-v276)
	v332 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 8)))
	__sv23, __sv23__h = base.Simd_p_i64x2_splat(v314 ^ v332)
	__sv24, __sv24__h = base.Simd_p_i64x2_splat(v332)
	__sv22, __sv22__h = base.Simd_p_fx56(m, __sv23, __sv23__h, v323, v323__h, __sv24, __sv24__h)
	base.Simd_p_v128_store64_lane(m, v24, int32(32), v315, __sv22, __sv22__h)
	v342 = v46 + int32(15958032)
	v347 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 32, 8)))
	v348 = int32(0)
	v350 = int32(16)
	v356, v356__h = base.Simd_p_fx55(m, v342, v36, v348-v276)
	v365 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 8)))
	__sv26, __sv26__h = base.Simd_p_i64x2_splat(v347 ^ v365)
	__sv27, __sv27__h = base.Simd_p_i64x2_splat(v365)
	__sv25, __sv25__h = base.Simd_p_fx56(m, __sv26, __sv26__h, v356, v356__h, __sv27, __sv27__h)
	base.Simd_p_v128_store64_lane(m, v36, int32(32), v348, __sv25, __sv25__h)
	v375 = v46 + int32(15958072)
	v383 = int32(base.Ui32((v54^int32(4))&int32(255)-int32(1)) >> (uint(int32(31)) % 32))
	v388 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 32, 8)))
	v389 = int32(0)
	v391 = int32(16)
	v397, v397__h = base.Simd_p_fx55(m, v375, l0, v389-v383)
	v406 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
	__sv29, __sv29__h = base.Simd_p_i64x2_splat(v388 ^ v406)
	__sv30, __sv30__h = base.Simd_p_i64x2_splat(v406)
	__sv28, __sv28__h = base.Simd_p_fx56(m, __sv29, __sv29__h, v397, v397__h, __sv30, __sv30__h)
	base.Simd_p_v128_store64_lane(m, l0, int32(32), v389, __sv28, __sv28__h)
	v416 = v46 + int32(15958112)
	v421 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 32, 8)))
	v422 = int32(0)
	v424 = int32(16)
	v430, v430__h = base.Simd_p_fx55(m, v416, v24, v422-v383)
	v439 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 8)))
	__sv32, __sv32__h = base.Simd_p_i64x2_splat(v421 ^ v439)
	__sv33, __sv33__h = base.Simd_p_i64x2_splat(v439)
	__sv31, __sv31__h = base.Simd_p_fx56(m, __sv32, __sv32__h, v430, v430__h, __sv33, __sv33__h)
	base.Simd_p_v128_store64_lane(m, v24, int32(32), v422, __sv31, __sv31__h)
	v449 = v46 + int32(15958152)
	v454 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 32, 8)))
	v455 = int32(0)
	v457 = int32(16)
	v463, v463__h = base.Simd_p_fx55(m, v449, v36, v455-v383)
	v472 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 8)))
	__sv35, __sv35__h = base.Simd_p_i64x2_splat(v454 ^ v472)
	__sv36, __sv36__h = base.Simd_p_i64x2_splat(v472)
	__sv34, __sv34__h = base.Simd_p_fx56(m, __sv35, __sv35__h, v463, v463__h, __sv36, __sv36__h)
	base.Simd_p_v128_store64_lane(m, v36, int32(32), v455, __sv34, __sv34__h)
	v482 = v46 + int32(15958192)
	v490 = int32(base.Ui32((v54^int32(5))&int32(255)-int32(1)) >> (uint(int32(31)) % 32))
	v495 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 32, 8)))
	v496 = int32(0)
	v498 = int32(16)
	v504, v504__h = base.Simd_p_fx55(m, v482, l0, v496-v490)
	v513 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
	__sv38, __sv38__h = base.Simd_p_i64x2_splat(v495 ^ v513)
	__sv39, __sv39__h = base.Simd_p_i64x2_splat(v513)
	__sv37, __sv37__h = base.Simd_p_fx56(m, __sv38, __sv38__h, v504, v504__h, __sv39, __sv39__h)
	base.Simd_p_v128_store64_lane(m, l0, int32(32), v496, __sv37, __sv37__h)
	v523 = v46 + int32(15958232)
	v528 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 32, 8)))
	v529 = int32(0)
	v531 = int32(16)
	v537, v537__h = base.Simd_p_fx55(m, v523, v24, v529-v490)
	v546 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 8)))
	__sv41, __sv41__h = base.Simd_p_i64x2_splat(v528 ^ v546)
	__sv42, __sv42__h = base.Simd_p_i64x2_splat(v546)
	__sv40, __sv40__h = base.Simd_p_fx56(m, __sv41, __sv41__h, v537, v537__h, __sv42, __sv42__h)
	base.Simd_p_v128_store64_lane(m, v24, int32(32), v529, __sv40, __sv40__h)
	v556 = v46 + int32(15958272)
	v561 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 32, 8)))
	v562 = int32(0)
	v564 = int32(16)
	v570, v570__h = base.Simd_p_fx55(m, v556, v36, v562-v490)
	v579 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 8)))
	__sv44, __sv44__h = base.Simd_p_i64x2_splat(v561 ^ v579)
	__sv45, __sv45__h = base.Simd_p_i64x2_splat(v579)
	__sv43, __sv43__h = base.Simd_p_fx56(m, __sv44, __sv44__h, v570, v570__h, __sv45, __sv45__h)
	base.Simd_p_v128_store64_lane(m, v36, int32(32), v562, __sv43, __sv43__h)
	v589 = v46 + int32(15958312)
	v597 = int32(base.Ui32((v54^int32(6))&int32(255)-int32(1)) >> (uint(int32(31)) % 32))
	v602 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 32, 8)))
	v603 = int32(0)
	v605 = int32(16)
	v611, v611__h = base.Simd_p_fx55(m, v589, l0, v603-v597)
	v620 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
	__sv47, __sv47__h = base.Simd_p_i64x2_splat(v602 ^ v620)
	__sv48, __sv48__h = base.Simd_p_i64x2_splat(v620)
	__sv46, __sv46__h = base.Simd_p_fx56(m, __sv47, __sv47__h, v611, v611__h, __sv48, __sv48__h)
	base.Simd_p_v128_store64_lane(m, l0, int32(32), v603, __sv46, __sv46__h)
	v630 = v46 + int32(15958352)
	v635 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 32, 8)))
	v636 = int32(0)
	v638 = int32(16)
	v644, v644__h = base.Simd_p_fx55(m, v630, v24, v636-v597)
	v653 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 8)))
	__sv50, __sv50__h = base.Simd_p_i64x2_splat(v635 ^ v653)
	__sv51, __sv51__h = base.Simd_p_i64x2_splat(v653)
	__sv49, __sv49__h = base.Simd_p_fx56(m, __sv50, __sv50__h, v644, v644__h, __sv51, __sv51__h)
	base.Simd_p_v128_store64_lane(m, v24, int32(32), v636, __sv49, __sv49__h)
	v663 = v46 + int32(15958392)
	v668 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 32, 8)))
	v669 = int32(0)
	v671 = int32(16)
	v677, v677__h = base.Simd_p_fx55(m, v663, v36, v669-v597)
	v686 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 8)))
	__sv53, __sv53__h = base.Simd_p_i64x2_splat(v668 ^ v686)
	__sv54, __sv54__h = base.Simd_p_i64x2_splat(v686)
	__sv52, __sv52__h = base.Simd_p_fx56(m, __sv53, __sv53__h, v677, v677__h, __sv54, __sv54__h)
	base.Simd_p_v128_store64_lane(m, v36, int32(32), v669, __sv52, __sv52__h)
	v696 = v46 + int32(15958432)
	v704 = int32(base.Ui32((v54^int32(7))&int32(255)-int32(1)) >> (uint(int32(31)) % 32))
	v709 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 32, 8)))
	v710 = int32(0)
	v712 = int32(16)
	v718, v718__h = base.Simd_p_fx55(m, v696, l0, v710-v704)
	v727 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
	__sv56, __sv56__h = base.Simd_p_i64x2_splat(v709 ^ v727)
	__sv57, __sv57__h = base.Simd_p_i64x2_splat(v727)
	__sv55, __sv55__h = base.Simd_p_fx56(m, __sv56, __sv56__h, v718, v718__h, __sv57, __sv57__h)
	base.Simd_p_v128_store64_lane(m, l0, int32(32), v710, __sv55, __sv55__h)
	v737 = v46 + int32(15958472)
	v742 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 32, 8)))
	v743 = int32(0)
	v745 = int32(16)
	v751, v751__h = base.Simd_p_fx55(m, v737, v24, v743-v704)
	v760 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 8)))
	__sv59, __sv59__h = base.Simd_p_i64x2_splat(v742 ^ v760)
	__sv60, __sv60__h = base.Simd_p_i64x2_splat(v760)
	__sv58, __sv58__h = base.Simd_p_fx56(m, __sv59, __sv59__h, v751, v751__h, __sv60, __sv60__h)
	base.Simd_p_v128_store64_lane(m, v24, int32(32), v743, __sv58, __sv58__h)
	v770 = v46 + int32(15958512)
	v775 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v770)), 32, 8)))
	v776 = int32(0)
	v778 = int32(16)
	v784, v784__h = base.Simd_p_fx55(m, v770, v36, v776-v704)
	v793 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 8)))
	__sv62, __sv62__h = base.Simd_p_i64x2_splat(v775 ^ v793)
	__sv63, __sv63__h = base.Simd_p_i64x2_splat(v793)
	__sv61, __sv61__h = base.Simd_p_fx56(m, __sv62, __sv62__h, v784, v784__h, __sv63, __sv63__h)
	base.Simd_p_v128_store64_lane(m, v36, int32(32), v776, __sv61, __sv61__h)
	v803 = v46 + int32(15958552)
	v811 = int32(base.Ui32((v54^int32(8))&int32(255)-int32(1)) >> (uint(int32(31)) % 32))
	v816 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803)), 32, 8)))
	v817 = int32(0)
	v819 = int32(16)
	v825, v825__h = base.Simd_p_fx55(m, v803, l0, v817-v811)
	v834 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
	__sv65, __sv65__h = base.Simd_p_i64x2_splat(v816 ^ v834)
	__sv66, __sv66__h = base.Simd_p_i64x2_splat(v834)
	__sv64, __sv64__h = base.Simd_p_fx56(m, __sv65, __sv65__h, v825, v825__h, __sv66, __sv66__h)
	base.Simd_p_v128_store64_lane(m, l0, int32(32), v817, __sv64, __sv64__h)
	v844 = v46 + int32(15958592)
	v849 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v844)), 32, 8)))
	v850 = int32(0)
	v852 = int32(16)
	v858, v858__h = base.Simd_p_fx55(m, v844, v24, v850-v811)
	v867 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 8)))
	__sv68, __sv68__h = base.Simd_p_i64x2_splat(v849 ^ v867)
	__sv69, __sv69__h = base.Simd_p_i64x2_splat(v867)
	__sv67, __sv67__h = base.Simd_p_fx56(m, __sv68, __sv68__h, v858, v858__h, __sv69, __sv69__h)
	base.Simd_p_v128_store64_lane(m, v24, int32(32), v850, __sv67, __sv67__h)
	v877 = v46 + int32(15958632)
	v882 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v877)), 32, 8)))
	v883 = int32(0)
	v885 = int32(16)
	v891, v891__h = base.Simd_p_fx55(m, v877, v36, v883-v811)
	v900 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 8)))
	__sv71, __sv71__h = base.Simd_p_i64x2_splat(v882 ^ v900)
	__sv72, __sv72__h = base.Simd_p_i64x2_splat(v900)
	__sv70, __sv70__h = base.Simd_p_fx56(m, __sv71, __sv71__h, v891, v891__h, __sv72, __sv72__h)
	base.Simd_p_v128_store64_lane(m, v36, int32(32), v883, __sv70, __sv70__h)
	v912 = int32(base.Ui32(l2&int32(128)) >> (uint(int32(7)) % 32))
	v914 = int32(0)
	v922 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v923 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v926 = int32(16)
	v931 = v914 - v912
	v925, v925__h, v927, v927__h, v929, v929__h, v932, v932__h = base.Simd_p_fx788(m, l0, v24, v931)
	v937, v937__h = base.Simd_p_fx53(m, v24, v925, v925__h, v932, v932__h)
	v941 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 36, 4)))
	v943 = (v923 ^ v941) & v931
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 36, 4))) = v943 ^ v941
	v946 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 4)))
	v948 = (v922 ^ v946) & v931
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 4))) = v948 ^ v946
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v923 ^ v943
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v948 ^ v922
	v962 = v11 + int32(88)
	v965 = int32(0)
	v967 = int32(16)
	v966, v966__h, v968, v968__h = base.Simd_p_fx789(m, l0, v36, v929, v929__h, v927, v927__h, v932, v932__h, v937, v937__h, v925, v925__h)
	v969 = int32(32)
	v970, v970__h = base.Simd_p_v128_load64_zero(m, v36, v969)
	__sv73, __sv73__h = base.Simd_p_i32x4_neg(v970, v970__h)
	base.Simd_p_v128_store64_lane(m, v962, v969, v965, __sv73, __sv73__h)
	base.Simd_p_fx790(m, v962, v968, v968__h, v966, v966__h)
	v985 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v962)), 32, 8)))
	v986 = int32(0)
	v988 = int32(16)
	v994, v994__h = base.Simd_p_fx55(m, v962, v36, v986-v912)
	v1003 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 8)))
	__sv75, __sv75__h = base.Simd_p_i64x2_splat(v985 ^ v1003)
	__sv76, __sv76__h = base.Simd_p_i64x2_splat(v1003)
	__sv74, __sv74__h = base.Simd_p_fx56(m, __sv75, __sv75__h, v994, v994__h, __sv76, __sv76__h)
	base.Simd_p_v128_store64_lane(m, v36, int32(32), v986, __sv74, __sv74__h)
	m.G0 = v11 + int32(128)
	return
}
func F_get_bookmark_hash_key(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v4 + int32(1)
	return l0 + int32(13)
}
func F_get_bool_argument(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v69 int32
	_ = v69
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v132 int32
	_ = v132
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v163 int32
	_ = v163
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = int32(1)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522060, 0, 4)))
	v17 = l1
	v18 = int32(8616459)
	goto L4
L1:
	;
	m.G0 = v7 + int32(16)
	return v208
L2:
	;
	if v38 == int32(0) {
		v208 = v9
		goto L1
	} else {
		goto L8
	}
L3:
	;
	v38 = v25 - v28
	goto L2
L4:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v23)), 0, 1))))
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v26)), 0, 1))))
	if v25 != v28 {
		goto L3
	} else {
		goto L6
	}
L5:
	;
	v38 = int32(0)
	goto L2
L6:
	;
	v30 = int32(1)
	if v23 != 0 {
		v17 = v17 + v30
		v18 = v18 + v30
		goto L4
	} else {
		goto L7
	}
L7:
	;
	goto L5
L8:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522060, 0, 4)))
	v48 = l1
	v49 = int32(8561953)
	goto L11
L9:
	;
	if v69 == int32(0) {
		v208 = v9
		goto L1
	} else {
		goto L15
	}
L10:
	;
	v69 = v56 - v59
	goto L9
L11:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 1))))
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v54)), 0, 1))))
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v57)), 0, 1))))
	if v56 != v59 {
		goto L10
	} else {
		goto L13
	}
L12:
	;
	v69 = int32(0)
	goto L9
L13:
	;
	v61 = int32(1)
	if v54 != 0 {
		v48 = v48 + v61
		v49 = v49 + v61
		goto L11
	} else {
		goto L14
	}
L14:
	;
	goto L12
L15:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522060, 0, 4)))
	v79 = l1
	v80 = int32(8821296)
	goto L18
L16:
	;
	if v100 == int32(0) {
		v208 = v9
		goto L1
	} else {
		goto L22
	}
L17:
	;
	v100 = v87 - v90
	goto L16
L18:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))))
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+v85)), 0, 1))))
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))))
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+v88)), 0, 1))))
	if v87 != v90 {
		goto L17
	} else {
		goto L20
	}
L19:
	;
	v100 = int32(0)
	goto L16
L20:
	;
	v92 = int32(1)
	if v85 != 0 {
		v79 = v79 + v92
		v80 = v80 + v92
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	v103 = int32(0)
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522060, 0, 4)))
	v111 = l1
	v112 = int32(8625645)
	goto L25
L23:
	;
	if v132 == int32(0) {
		v208 = v103
		goto L1
	} else {
		goto L29
	}
L24:
	;
	v132 = v119 - v122
	goto L23
L25:
	;
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 1))))
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v117)), 0, 1))))
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))))
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v120)), 0, 1))))
	if v119 != v122 {
		goto L24
	} else {
		goto L27
	}
L26:
	;
	v132 = int32(0)
	goto L23
L27:
	;
	v124 = int32(1)
	if v117 != 0 {
		v111 = v111 + v124
		v112 = v112 + v124
		goto L25
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522060, 0, 4)))
	v142 = l1
	v143 = int32(8609679)
	goto L32
L30:
	;
	if v163 == int32(0) {
		v208 = v103
		goto L1
	} else {
		goto L36
	}
L31:
	;
	v163 = v150 - v153
	goto L30
L32:
	;
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 1))))
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141+v148)), 0, 1))))
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 1))))
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141+v151)), 0, 1))))
	if v150 != v153 {
		goto L31
	} else {
		goto L34
	}
L33:
	;
	v163 = int32(0)
	goto L30
L34:
	;
	v155 = int32(1)
	if v148 != 0 {
		v142 = v142 + v155
		v143 = v143 + v155
		goto L32
	} else {
		goto L35
	}
L35:
	;
	goto L33
L36:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522060, 0, 4)))
	v173 = l1
	v174 = int32(8826259)
	goto L39
L37:
	;
	if v194 == int32(0) {
		v208 = v103
		goto L1
	} else {
		goto L43
	}
L38:
	;
	v194 = v181 - v184
	goto L37
L39:
	;
	v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 1))))
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v179)), 0, 1))))
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 1))))
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v182)), 0, 1))))
	if v181 != v184 {
		goto L38
	} else {
		goto L41
	}
L40:
	;
	v194 = int32(0)
	goto L37
L41:
	;
	v186 = int32(1)
	if v179 != 0 {
		v173 = v173 + v186
		v174 = v174 + v186
		goto L39
	} else {
		goto L42
	}
L42:
	;
	goto L40
L43:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v197
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = l1
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18541956, 0, 4)))
	m.T0[v203].(func(*base.Module, int32, int32, int32))(m, int32(1), int32(8859468), v7)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	return int32(0)
L45:
	;
	v208 = v103
	goto L1
}
func F_get_charset_name(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	F___pthread_once(m)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		if base.Ui32(int32(4095)) < base.Ui32(l0) {
			v20 = int32(8800708)
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0<<(uint(int32(2))%32))), 18919296, 4)))
			if v12 == int32(0) {
				v20 = int32(8800708)
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
				if v15 != l0 {
					v20 = int32(8800708)
				} else {
					v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
					if v17 != 0 {
						v20 = v17
					} else {
						v20 = int32(8800708)
					}
				}
			}
		}
		return v20
	}
}
