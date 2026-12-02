package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F_DateGreaterThan(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	v6 = int32(1)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v8 < v7 {
		v50 = v6
	} else {
		if v7 != v8 {
			v50 = int32(0)
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			if v12 < v11 {
				v50 = v6
			} else {
				if v11 != v12 {
					v50 = int32(0)
				} else {
					v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
					if v16 < v15 {
						v50 = v6
					} else {
						v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
						if v18 == v19 {
							v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							if v22 < v21 {
								v50 = v6
							} else {
								v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
								if v24 != v25 {
									v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
									v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
									if v33 != v34 {
										v50 = int32(0)
									} else {
										v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
										if v36 != v37 {
											v50 = int32(0)
										} else {
											v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
											if v39 != v40 {
												v50 = int32(0)
											} else {
												v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
												if v43 < v42 {
													v50 = v6
												} else {
													v50 = int32(0)
												}
											}
										}
									}
								} else {
									v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									if v27 != v28 {
										v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
										v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
										if v33 != v34 {
											v50 = int32(0)
										} else {
											v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
											if v36 != v37 {
												v50 = int32(0)
											} else {
												v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												if v39 != v40 {
													v50 = int32(0)
												} else {
													v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
													if v43 < v42 {
														v50 = v6
													} else {
														v50 = int32(0)
													}
												}
											}
										}
									} else {
										v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										if v31 < v30 {
											v50 = v6
										} else {
											v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
											v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
											if v33 != v34 {
												v50 = int32(0)
											} else {
												v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
												if v36 != v37 {
													v50 = int32(0)
												} else {
													v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													if v39 != v40 {
														v50 = int32(0)
													} else {
														v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
														if v43 < v42 {
															v50 = v6
														} else {
															v50 = int32(0)
														}
													}
												}
											}
										}
									}
								}
							}
						} else {
							v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
							if v24 != v25 {
								v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
								if v33 != v34 {
									v50 = int32(0)
								} else {
									v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									if v36 != v37 {
										v50 = int32(0)
									} else {
										v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										if v39 != v40 {
											v50 = int32(0)
										} else {
											v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											if v43 < v42 {
												v50 = v6
											} else {
												v50 = int32(0)
											}
										}
									}
								}
							} else {
								v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
								if v27 != v28 {
									v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
									v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
									if v33 != v34 {
										v50 = int32(0)
									} else {
										v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
										if v36 != v37 {
											v50 = int32(0)
										} else {
											v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
											if v39 != v40 {
												v50 = int32(0)
											} else {
												v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
												if v43 < v42 {
													v50 = v6
												} else {
													v50 = int32(0)
												}
											}
										}
									}
								} else {
									v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									if v31 < v30 {
										v50 = v6
									} else {
										v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
										v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
										if v33 != v34 {
											v50 = int32(0)
										} else {
											v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
											if v36 != v37 {
												v50 = int32(0)
											} else {
												v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												if v39 != v40 {
													v50 = int32(0)
												} else {
													v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
													if v43 < v42 {
														v50 = v6
													} else {
														v50 = int32(0)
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
	return v50
}
func F_DecodeSubjKeyId(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v99 int32
	_ = v99
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v178 int32
	_ = v178
	v5 = int32(0)
	v12 = int32(-140)
	if l0 == v5 {
		v178 = v12
	} else {
		if l1 == int32(0) {
			v178 = v12
		} else {
			if base.Ui32(l1) < base.Ui32(int32(2)) {
				v178 = v12
			} else {
				v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
				if v19 != int32(4) {
					v178 = v12
				} else {
					v22 = int32(2)
					v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
					v24 = base.I32_extend8_s(v23)
					if v24 < int32(0) {
						v28 = v23 & int32(127)
						if v24 != int32(-128) {
							if v28 == int32(1) {
								v46 = int32(3)
								if base.Ui32(l1) < base.Ui32(v46) {
									v178 = v12
								} else {
									v50 = int32(128)
									v51 = v46
									v52 = int32(3)
									v53 = v23 & v52
									if base.Ui32(v28-int32(1)) < base.Ui32(v52) {
										v99 = int32(0)
										v106 = int32(2)
										v112 = v99
										v113 = v106 + l0
										v115 = v53
										for {
											v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))))
											v122 = v119 | v112<<(uint(int32(8))%32)
											v123 = int32(1)
											v126 = v115 - v123
											if v126 != 0 {
												v112 = v122
												v113 = v113 + v123
												v115 = v126
												continue
											} else {
												break
											}
											break
										}
										v131 = v122
									} else {
										v68 = int32(0)
										for {
											v75 = v68 + int32(4)
											if v23&int32(124) != v75 {
												v68 = v75
												continue
											} else {
												break
											}
											break
										}
										v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v75-int32(2))), 0, 4)))
										v86 = int32(8)
										v90 = int32(base.Ui32((v80^base.I32_rotr(v80, int32(16)))&int32(-16711936))>>(uint(v86)%32)) ^ base.I32_rotr(v80, v86)
										if v53 == int32(0) {
											v131 = v90
										} else {
											v99 = v90
											v106 = v68 + int32(6)
											v112 = v99
											v113 = v106 + l0
											v115 = v53
											for {
												v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))))
												v122 = v119 | v112<<(uint(int32(8))%32)
												v123 = int32(1)
												v126 = v115 - v123
												if v126 != 0 {
													v112 = v122
													v113 = v113 + v123
													v115 = v126
													continue
												} else {
													break
												}
												break
											}
											v131 = v122
										}
									}
									v142 = v131
									v143 = v51
									v146 = v50
									if v142 < int32(0) {
										v178 = v12
									} else {
										if base.Ui32(v142) < base.Ui32(v146) {
											v178 = v12
										} else {
											v156 = v142
											v157 = v143
											if base.Ui32(l1) < base.Ui32(v156+v157) {
												v178 = v12
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v156
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l0 + v157
												v178 = int32(0)
											}
										}
									}
								}
							} else {
								if base.Ui32(int32(4)) < base.Ui32(v28) {
									v178 = v12
								} else {
									v41 = int32(1) << (uint(v28<<(uint(int32(3))%32)-int32(8)) % 32)
									v43 = v28 + int32(2)
									if base.Ui32(l1) < base.Ui32(v43) {
										v178 = v12
									} else {
										if v28 != 0 {
											v50 = v41
											v51 = v43
											v52 = int32(3)
											v53 = v23 & v52
											if base.Ui32(v28-int32(1)) < base.Ui32(v52) {
												v99 = int32(0)
												v106 = int32(2)
												v112 = v99
												v113 = v106 + l0
												v115 = v53
												for {
													v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))))
													v122 = v119 | v112<<(uint(int32(8))%32)
													v123 = int32(1)
													v126 = v115 - v123
													if v126 != 0 {
														v112 = v122
														v113 = v113 + v123
														v115 = v126
														continue
													} else {
														break
													}
													break
												}
												v131 = v122
											} else {
												v68 = int32(0)
												for {
													v75 = v68 + int32(4)
													if v23&int32(124) != v75 {
														v68 = v75
														continue
													} else {
														break
													}
													break
												}
												v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v75-int32(2))), 0, 4)))
												v86 = int32(8)
												v90 = int32(base.Ui32((v80^base.I32_rotr(v80, int32(16)))&int32(-16711936))>>(uint(v86)%32)) ^ base.I32_rotr(v80, v86)
												if v53 == int32(0) {
													v131 = v90
												} else {
													v99 = v90
													v106 = v68 + int32(6)
													v112 = v99
													v113 = v106 + l0
													v115 = v53
													for {
														v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))))
														v122 = v119 | v112<<(uint(int32(8))%32)
														v123 = int32(1)
														v126 = v115 - v123
														if v126 != 0 {
															v112 = v122
															v113 = v113 + v123
															v115 = v126
															continue
														} else {
															break
														}
														break
													}
													v131 = v122
												}
											}
											v142 = v131
											v143 = v51
											v146 = v50
										} else {
											v142 = int32(0)
											v143 = v22
											v146 = v41
										}
										if v142 < int32(0) {
											v178 = v12
										} else {
											if base.Ui32(v142) < base.Ui32(v146) {
												v178 = v12
											} else {
												v156 = v142
												v157 = v143
												if base.Ui32(l1) < base.Ui32(v156+v157) {
													v178 = v12
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v156
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l0 + v157
													v178 = int32(0)
												}
											}
										}
									}
								}
							}
						} else {
							v41 = v5
							v43 = v28 + int32(2)
							if base.Ui32(l1) < base.Ui32(v43) {
								v178 = v12
							} else {
								if v28 != 0 {
									v50 = v41
									v51 = v43
									v52 = int32(3)
									v53 = v23 & v52
									if base.Ui32(v28-int32(1)) < base.Ui32(v52) {
										v99 = int32(0)
										v106 = int32(2)
										v112 = v99
										v113 = v106 + l0
										v115 = v53
										for {
											v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))))
											v122 = v119 | v112<<(uint(int32(8))%32)
											v123 = int32(1)
											v126 = v115 - v123
											if v126 != 0 {
												v112 = v122
												v113 = v113 + v123
												v115 = v126
												continue
											} else {
												break
											}
											break
										}
										v131 = v122
									} else {
										v68 = int32(0)
										for {
											v75 = v68 + int32(4)
											if v23&int32(124) != v75 {
												v68 = v75
												continue
											} else {
												break
											}
											break
										}
										v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v75-int32(2))), 0, 4)))
										v86 = int32(8)
										v90 = int32(base.Ui32((v80^base.I32_rotr(v80, int32(16)))&int32(-16711936))>>(uint(v86)%32)) ^ base.I32_rotr(v80, v86)
										if v53 == int32(0) {
											v131 = v90
										} else {
											v99 = v90
											v106 = v68 + int32(6)
											v112 = v99
											v113 = v106 + l0
											v115 = v53
											for {
												v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))))
												v122 = v119 | v112<<(uint(int32(8))%32)
												v123 = int32(1)
												v126 = v115 - v123
												if v126 != 0 {
													v112 = v122
													v113 = v113 + v123
													v115 = v126
													continue
												} else {
													break
												}
												break
											}
											v131 = v122
										}
									}
									v142 = v131
									v143 = v51
									v146 = v50
								} else {
									v142 = int32(0)
									v143 = v22
									v146 = v41
								}
								if v142 < int32(0) {
									v178 = v12
								} else {
									if base.Ui32(v142) < base.Ui32(v146) {
										v178 = v12
									} else {
										v156 = v142
										v157 = v143
										if base.Ui32(l1) < base.Ui32(v156+v157) {
											v178 = v12
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v156
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l0 + v157
											v178 = int32(0)
										}
									}
								}
							}
						}
					} else {
						v156 = v23
						v157 = v22
						if base.Ui32(l1) < base.Ui32(v156+v157) {
							v178 = v12
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v156
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l0 + v157
							v178 = int32(0)
						}
					}
				}
			}
		}
	}
	return v178
}
func F_DecryptContent(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v24 int32
	_ = v24
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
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
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v95, v95__h uint64
	_, _ = v95, v95__h
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v142 int32
	_ = v142
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	v5 = int32(0)
	v12, v12__h = 0x0, 0x0
	v13 = m.G0
	v15 = v13 - int32(432)
	m.G0 = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 92, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 88, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 84, 4))) = v5
	v24 = v15 + int32(96)
	base.MemoryFill(m, v24, v5, int32(336))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 140, 4))) = int32(14)
	v37 = F_GetASN_Items(m, int32(15938416), v24, int32(5), v5, l0, v15+int32(92), l1)
	mBase = m.M
	if v37 != 0 {
		v189 = v37
		m.G0 = v15 + int32(432)
		return v189
	} else {
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 136, 4)))
		if base.Ui32(v38-int32(11)) < base.Ui32(int32(-2)) {
			v189 = int32(-148)
			m.G0 = v15 + int32(432)
			return v189
		} else {
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4)))
			v45 = v44 + v38
			v46 = int32(1)
			v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45-v46)), 0, 1))))
			v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45-int32(2))), 0, 1))))
			switch v52 - v46 {
			case 0:
				v55 = int32(3)
				if v48 != v55 {
					v189 = int32(-133)
					m.G0 = v15 + int32(432)
					return v189
				} else {
					v72 = v55
					v73 = v5
					v74 = int32(12)
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 164, 4)))
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 160, 4)))
					v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 205, 1))))
					if v77 != 0 {
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 188, 4)))
						v88 = v78
						v89 = v15 + int32(192)
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
						if v73 == int32(0) {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 144, 8))) = int64(0)
							v95, v95__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v15, int32(128), v95, v95__h)
							base.Simd_p_v128_store(m, v15, int32(112), v12, v12__h)
							v100 = int32(96)
							base.Simd_p_v128_store(m, v15, v100, v12, v12__h)
							v102 = int32(4)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 148, 1))) = uint8(v102)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4))) = v15 + int32(84)
							v107 = int32(0)
							v115 = F_GetASN_Items(m, int32(15938436), v15+v100, int32(2), v107, v76, v15+int32(88), v75)
							mBase = m.M
							if v115 != 0 {
								v189 = v115
								m.G0 = v15 + int32(432)
								return v189
							} else {
								v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 104, 4)))
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 108, 4)))
								v176 = v72
								v177 = v116
								v178 = v107
								v179 = v117
								v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 84, 4)))
								v184 = F_wc_CryptKey(m, l2, l3, v177, v179, v180, v176, v88, v90, v74, v15+int32(16), int32(0), v178)
								mBase = m.M
								v187 = m.ExcPending
								if v187 != 0 {
									return int32(0)
								} else {
									if v184 != 0 {
										v189 = v184
									} else {
										if v90 != 0 {
											base.MemoryCopy(m, l0, v88, v90)
										} else {
										}
										v189 = v90
									}
									m.G0 = v15 + int32(432)
									return v189
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = int32(64)
							v121 = v15 + int32(96)
							v122 = int32(0)
							base.MemoryFill(m, v121, v122, int32(336))
							v125 = int32(4)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 232, 1))) = uint8(v125)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 136, 4))) = int32(9)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4))) = int32(15938216)
							v131 = int32(6)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 148, 1))) = uint8(v131)
							v133 = int32(5)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 428, 1))) = uint8(v133)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 392, 4))) = v125
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 308, 4))) = int32(15)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 216, 4))) = v15 + int32(84)
							v142 = int32(12)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 416, 4))) = v15 + v142
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 412, 4))) = v15 + int32(16)
							v155 = F_GetASN_Items(m, int32(15938448), v121, v142, v122, v76, v15+int32(88), v75)
							mBase = m.M
							if v155 != 0 {
								v189 = v155
								m.G0 = v15 + int32(432)
								return v189
							} else {
								v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 396, 4)))
								if v156 <= int32(2142468815) {
									if v156 == int32(21728221) {
										v171 = int32(3)
									} else {
										if v156 != int32(2097410348) {
											v171 = v156
										} else {
											v171 = int32(2)
										}
									}
								} else {
									if v156 == int32(2142468816) {
										v171 = int32(4)
									} else {
										if v156 != int32(2142468856) {
											v171 = v156
										} else {
											v171 = int32(5)
										}
									}
								}
								v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 312, 4)))
								v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 188, 4)))
								v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 192, 4)))
								v176 = v171
								v177 = v173
								v178 = v172
								v179 = v174
								v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 84, 4)))
								v184 = F_wc_CryptKey(m, l2, l3, v177, v179, v180, v176, v88, v90, v74, v15+int32(16), int32(0), v178)
								mBase = m.M
								v187 = m.ExcPending
								if v187 != 0 {
									return int32(0)
								} else {
									if v184 != 0 {
										v189 = v184
									} else {
										if v90 != 0 {
											base.MemoryCopy(m, l0, v88, v90)
										} else {
										}
										v189 = v90
									}
									m.G0 = v15 + int32(432)
									return v189
								}
							}
						}
					} else {
						v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 233, 1))))
						if v81 == int32(0) {
							v189 = int32(-143)
							m.G0 = v15 + int32(432)
							return v189
						} else {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 216, 4)))
							v88 = v85
							v89 = v15 + int32(220)
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
							if v73 == int32(0) {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 144, 8))) = int64(0)
								v95, v95__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v15, int32(128), v95, v95__h)
								base.Simd_p_v128_store(m, v15, int32(112), v12, v12__h)
								v100 = int32(96)
								base.Simd_p_v128_store(m, v15, v100, v12, v12__h)
								v102 = int32(4)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 148, 1))) = uint8(v102)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4))) = v15 + int32(84)
								v107 = int32(0)
								v115 = F_GetASN_Items(m, int32(15938436), v15+v100, int32(2), v107, v76, v15+int32(88), v75)
								mBase = m.M
								if v115 != 0 {
									v189 = v115
									m.G0 = v15 + int32(432)
									return v189
								} else {
									v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 104, 4)))
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 108, 4)))
									v176 = v72
									v177 = v116
									v178 = v107
									v179 = v117
									v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 84, 4)))
									v184 = F_wc_CryptKey(m, l2, l3, v177, v179, v180, v176, v88, v90, v74, v15+int32(16), int32(0), v178)
									mBase = m.M
									v187 = m.ExcPending
									if v187 != 0 {
										return int32(0)
									} else {
										if v184 != 0 {
											v189 = v184
										} else {
											if v90 != 0 {
												base.MemoryCopy(m, l0, v88, v90)
											} else {
											}
											v189 = v90
										}
										m.G0 = v15 + int32(432)
										return v189
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = int32(64)
								v121 = v15 + int32(96)
								v122 = int32(0)
								base.MemoryFill(m, v121, v122, int32(336))
								v125 = int32(4)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 232, 1))) = uint8(v125)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 136, 4))) = int32(9)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4))) = int32(15938216)
								v131 = int32(6)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 148, 1))) = uint8(v131)
								v133 = int32(5)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 428, 1))) = uint8(v133)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 392, 4))) = v125
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 308, 4))) = int32(15)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 216, 4))) = v15 + int32(84)
								v142 = int32(12)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 416, 4))) = v15 + v142
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 412, 4))) = v15 + int32(16)
								v155 = F_GetASN_Items(m, int32(15938448), v121, v142, v122, v76, v15+int32(88), v75)
								mBase = m.M
								if v155 != 0 {
									v189 = v155
									m.G0 = v15 + int32(432)
									return v189
								} else {
									v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 396, 4)))
									if v156 <= int32(2142468815) {
										if v156 == int32(21728221) {
											v171 = int32(3)
										} else {
											if v156 != int32(2097410348) {
												v171 = v156
											} else {
												v171 = int32(2)
											}
										}
									} else {
										if v156 == int32(2142468816) {
											v171 = int32(4)
										} else {
											if v156 != int32(2142468856) {
												v171 = v156
											} else {
												v171 = int32(5)
											}
										}
									}
									v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 312, 4)))
									v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 188, 4)))
									v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 192, 4)))
									v176 = v171
									v177 = v173
									v178 = v172
									v179 = v174
									v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 84, 4)))
									v184 = F_wc_CryptKey(m, l2, l3, v177, v179, v180, v176, v88, v90, v74, v15+int32(16), int32(0), v178)
									mBase = m.M
									v187 = m.ExcPending
									if v187 != 0 {
										return int32(0)
									} else {
										if v184 != 0 {
											v189 = v184
										} else {
											if v90 != 0 {
												base.MemoryCopy(m, l0, v88, v90)
											} else {
											}
											v189 = v90
										}
										m.G0 = v15 + int32(432)
										return v189
									}
								}
							}
						}
					}
				}
			default:
				v189 = int32(-154)
				m.G0 = v15 + int32(432)
				return v189
			case 4:
				v62 = int32(0)
				switch v48 - int32(3) {
				case 0:
					v72 = v62
					v73 = int32(0)
					v74 = int32(5)
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 164, 4)))
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 160, 4)))
					v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 205, 1))))
					if v77 != 0 {
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 188, 4)))
						v88 = v78
						v89 = v15 + int32(192)
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
						if v73 == int32(0) {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 144, 8))) = int64(0)
							v95, v95__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v15, int32(128), v95, v95__h)
							base.Simd_p_v128_store(m, v15, int32(112), v12, v12__h)
							v100 = int32(96)
							base.Simd_p_v128_store(m, v15, v100, v12, v12__h)
							v102 = int32(4)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 148, 1))) = uint8(v102)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4))) = v15 + int32(84)
							v107 = int32(0)
							v115 = F_GetASN_Items(m, int32(15938436), v15+v100, int32(2), v107, v76, v15+int32(88), v75)
							mBase = m.M
							if v115 != 0 {
								v189 = v115
								m.G0 = v15 + int32(432)
								return v189
							} else {
								v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 104, 4)))
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 108, 4)))
								v176 = v72
								v177 = v116
								v178 = v107
								v179 = v117
								v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 84, 4)))
								v184 = F_wc_CryptKey(m, l2, l3, v177, v179, v180, v176, v88, v90, v74, v15+int32(16), int32(0), v178)
								mBase = m.M
								v187 = m.ExcPending
								if v187 != 0 {
									return int32(0)
								} else {
									if v184 != 0 {
										v189 = v184
									} else {
										if v90 != 0 {
											base.MemoryCopy(m, l0, v88, v90)
										} else {
										}
										v189 = v90
									}
									m.G0 = v15 + int32(432)
									return v189
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = int32(64)
							v121 = v15 + int32(96)
							v122 = int32(0)
							base.MemoryFill(m, v121, v122, int32(336))
							v125 = int32(4)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 232, 1))) = uint8(v125)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 136, 4))) = int32(9)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4))) = int32(15938216)
							v131 = int32(6)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 148, 1))) = uint8(v131)
							v133 = int32(5)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 428, 1))) = uint8(v133)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 392, 4))) = v125
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 308, 4))) = int32(15)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 216, 4))) = v15 + int32(84)
							v142 = int32(12)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 416, 4))) = v15 + v142
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 412, 4))) = v15 + int32(16)
							v155 = F_GetASN_Items(m, int32(15938448), v121, v142, v122, v76, v15+int32(88), v75)
							mBase = m.M
							if v155 != 0 {
								v189 = v155
								m.G0 = v15 + int32(432)
								return v189
							} else {
								v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 396, 4)))
								if v156 <= int32(2142468815) {
									if v156 == int32(21728221) {
										v171 = int32(3)
									} else {
										if v156 != int32(2097410348) {
											v171 = v156
										} else {
											v171 = int32(2)
										}
									}
								} else {
									if v156 == int32(2142468816) {
										v171 = int32(4)
									} else {
										if v156 != int32(2142468856) {
											v171 = v156
										} else {
											v171 = int32(5)
										}
									}
								}
								v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 312, 4)))
								v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 188, 4)))
								v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 192, 4)))
								v176 = v171
								v177 = v173
								v178 = v172
								v179 = v174
								v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 84, 4)))
								v184 = F_wc_CryptKey(m, l2, l3, v177, v179, v180, v176, v88, v90, v74, v15+int32(16), int32(0), v178)
								mBase = m.M
								v187 = m.ExcPending
								if v187 != 0 {
									return int32(0)
								} else {
									if v184 != 0 {
										v189 = v184
									} else {
										if v90 != 0 {
											base.MemoryCopy(m, l0, v88, v90)
										} else {
										}
										v189 = v90
									}
									m.G0 = v15 + int32(432)
									return v189
								}
							}
						}
					} else {
						v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 233, 1))))
						if v81 == int32(0) {
							v189 = int32(-143)
							m.G0 = v15 + int32(432)
							return v189
						} else {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 216, 4)))
							v88 = v85
							v89 = v15 + int32(220)
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
							if v73 == int32(0) {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 144, 8))) = int64(0)
								v95, v95__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v15, int32(128), v95, v95__h)
								base.Simd_p_v128_store(m, v15, int32(112), v12, v12__h)
								v100 = int32(96)
								base.Simd_p_v128_store(m, v15, v100, v12, v12__h)
								v102 = int32(4)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 148, 1))) = uint8(v102)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4))) = v15 + int32(84)
								v107 = int32(0)
								v115 = F_GetASN_Items(m, int32(15938436), v15+v100, int32(2), v107, v76, v15+int32(88), v75)
								mBase = m.M
								if v115 != 0 {
									v189 = v115
									m.G0 = v15 + int32(432)
									return v189
								} else {
									v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 104, 4)))
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 108, 4)))
									v176 = v72
									v177 = v116
									v178 = v107
									v179 = v117
									v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 84, 4)))
									v184 = F_wc_CryptKey(m, l2, l3, v177, v179, v180, v176, v88, v90, v74, v15+int32(16), int32(0), v178)
									mBase = m.M
									v187 = m.ExcPending
									if v187 != 0 {
										return int32(0)
									} else {
										if v184 != 0 {
											v189 = v184
										} else {
											if v90 != 0 {
												base.MemoryCopy(m, l0, v88, v90)
											} else {
											}
											v189 = v90
										}
										m.G0 = v15 + int32(432)
										return v189
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = int32(64)
								v121 = v15 + int32(96)
								v122 = int32(0)
								base.MemoryFill(m, v121, v122, int32(336))
								v125 = int32(4)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 232, 1))) = uint8(v125)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 136, 4))) = int32(9)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4))) = int32(15938216)
								v131 = int32(6)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 148, 1))) = uint8(v131)
								v133 = int32(5)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 428, 1))) = uint8(v133)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 392, 4))) = v125
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 308, 4))) = int32(15)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 216, 4))) = v15 + int32(84)
								v142 = int32(12)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 416, 4))) = v15 + v142
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 412, 4))) = v15 + int32(16)
								v155 = F_GetASN_Items(m, int32(15938448), v121, v142, v122, v76, v15+int32(88), v75)
								mBase = m.M
								if v155 != 0 {
									v189 = v155
									m.G0 = v15 + int32(432)
									return v189
								} else {
									v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 396, 4)))
									if v156 <= int32(2142468815) {
										if v156 == int32(21728221) {
											v171 = int32(3)
										} else {
											if v156 != int32(2097410348) {
												v171 = v156
											} else {
												v171 = int32(2)
											}
										}
									} else {
										if v156 == int32(2142468816) {
											v171 = int32(4)
										} else {
											if v156 != int32(2142468856) {
												v171 = v156
											} else {
												v171 = int32(5)
											}
										}
									}
									v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 312, 4)))
									v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 188, 4)))
									v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 192, 4)))
									v176 = v171
									v177 = v173
									v178 = v172
									v179 = v174
									v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 84, 4)))
									v184 = F_wc_CryptKey(m, l2, l3, v177, v179, v180, v176, v88, v90, v74, v15+int32(16), int32(0), v178)
									mBase = m.M
									v187 = m.ExcPending
									if v187 != 0 {
										return int32(0)
									} else {
										if v184 != 0 {
											v189 = v184
										} else {
											if v90 != 0 {
												base.MemoryCopy(m, l0, v88, v90)
											} else {
											}
											v189 = v90
										}
										m.G0 = v15 + int32(432)
										return v189
									}
								}
							}
						}
					}
				default:
					v189 = int32(-133)
					m.G0 = v15 + int32(432)
					return v189
				case 7:
					v72 = int32(2)
					v73 = int32(0)
					v74 = int32(5)
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 164, 4)))
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 160, 4)))
					v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 205, 1))))
					if v77 != 0 {
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 188, 4)))
						v88 = v78
						v89 = v15 + int32(192)
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
						if v73 == int32(0) {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 144, 8))) = int64(0)
							v95, v95__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v15, int32(128), v95, v95__h)
							base.Simd_p_v128_store(m, v15, int32(112), v12, v12__h)
							v100 = int32(96)
							base.Simd_p_v128_store(m, v15, v100, v12, v12__h)
							v102 = int32(4)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 148, 1))) = uint8(v102)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4))) = v15 + int32(84)
							v107 = int32(0)
							v115 = F_GetASN_Items(m, int32(15938436), v15+v100, int32(2), v107, v76, v15+int32(88), v75)
							mBase = m.M
							if v115 != 0 {
								v189 = v115
								m.G0 = v15 + int32(432)
								return v189
							} else {
								v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 104, 4)))
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 108, 4)))
								v176 = v72
								v177 = v116
								v178 = v107
								v179 = v117
								v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 84, 4)))
								v184 = F_wc_CryptKey(m, l2, l3, v177, v179, v180, v176, v88, v90, v74, v15+int32(16), int32(0), v178)
								mBase = m.M
								v187 = m.ExcPending
								if v187 != 0 {
									return int32(0)
								} else {
									if v184 != 0 {
										v189 = v184
									} else {
										if v90 != 0 {
											base.MemoryCopy(m, l0, v88, v90)
										} else {
										}
										v189 = v90
									}
									m.G0 = v15 + int32(432)
									return v189
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = int32(64)
							v121 = v15 + int32(96)
							v122 = int32(0)
							base.MemoryFill(m, v121, v122, int32(336))
							v125 = int32(4)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 232, 1))) = uint8(v125)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 136, 4))) = int32(9)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4))) = int32(15938216)
							v131 = int32(6)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 148, 1))) = uint8(v131)
							v133 = int32(5)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 428, 1))) = uint8(v133)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 392, 4))) = v125
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 308, 4))) = int32(15)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 216, 4))) = v15 + int32(84)
							v142 = int32(12)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 416, 4))) = v15 + v142
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 412, 4))) = v15 + int32(16)
							v155 = F_GetASN_Items(m, int32(15938448), v121, v142, v122, v76, v15+int32(88), v75)
							mBase = m.M
							if v155 != 0 {
								v189 = v155
								m.G0 = v15 + int32(432)
								return v189
							} else {
								v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 396, 4)))
								if v156 <= int32(2142468815) {
									if v156 == int32(21728221) {
										v171 = int32(3)
									} else {
										if v156 != int32(2097410348) {
											v171 = v156
										} else {
											v171 = int32(2)
										}
									}
								} else {
									if v156 == int32(2142468816) {
										v171 = int32(4)
									} else {
										if v156 != int32(2142468856) {
											v171 = v156
										} else {
											v171 = int32(5)
										}
									}
								}
								v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 312, 4)))
								v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 188, 4)))
								v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 192, 4)))
								v176 = v171
								v177 = v173
								v178 = v172
								v179 = v174
								v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 84, 4)))
								v184 = F_wc_CryptKey(m, l2, l3, v177, v179, v180, v176, v88, v90, v74, v15+int32(16), int32(0), v178)
								mBase = m.M
								v187 = m.ExcPending
								if v187 != 0 {
									return int32(0)
								} else {
									if v184 != 0 {
										v189 = v184
									} else {
										if v90 != 0 {
											base.MemoryCopy(m, l0, v88, v90)
										} else {
										}
										v189 = v90
									}
									m.G0 = v15 + int32(432)
									return v189
								}
							}
						}
					} else {
						v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 233, 1))))
						if v81 == int32(0) {
							v189 = int32(-143)
							m.G0 = v15 + int32(432)
							return v189
						} else {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 216, 4)))
							v88 = v85
							v89 = v15 + int32(220)
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
							if v73 == int32(0) {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 144, 8))) = int64(0)
								v95, v95__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v15, int32(128), v95, v95__h)
								base.Simd_p_v128_store(m, v15, int32(112), v12, v12__h)
								v100 = int32(96)
								base.Simd_p_v128_store(m, v15, v100, v12, v12__h)
								v102 = int32(4)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 148, 1))) = uint8(v102)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4))) = v15 + int32(84)
								v107 = int32(0)
								v115 = F_GetASN_Items(m, int32(15938436), v15+v100, int32(2), v107, v76, v15+int32(88), v75)
								mBase = m.M
								if v115 != 0 {
									v189 = v115
									m.G0 = v15 + int32(432)
									return v189
								} else {
									v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 104, 4)))
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 108, 4)))
									v176 = v72
									v177 = v116
									v178 = v107
									v179 = v117
									v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 84, 4)))
									v184 = F_wc_CryptKey(m, l2, l3, v177, v179, v180, v176, v88, v90, v74, v15+int32(16), int32(0), v178)
									mBase = m.M
									v187 = m.ExcPending
									if v187 != 0 {
										return int32(0)
									} else {
										if v184 != 0 {
											v189 = v184
										} else {
											if v90 != 0 {
												base.MemoryCopy(m, l0, v88, v90)
											} else {
											}
											v189 = v90
										}
										m.G0 = v15 + int32(432)
										return v189
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = int32(64)
								v121 = v15 + int32(96)
								v122 = int32(0)
								base.MemoryFill(m, v121, v122, int32(336))
								v125 = int32(4)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 232, 1))) = uint8(v125)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 136, 4))) = int32(9)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4))) = int32(15938216)
								v131 = int32(6)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 148, 1))) = uint8(v131)
								v133 = int32(5)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 428, 1))) = uint8(v133)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 392, 4))) = v125
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 308, 4))) = int32(15)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 216, 4))) = v15 + int32(84)
								v142 = int32(12)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 416, 4))) = v15 + v142
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 412, 4))) = v15 + int32(16)
								v155 = F_GetASN_Items(m, int32(15938448), v121, v142, v122, v76, v15+int32(88), v75)
								mBase = m.M
								if v155 != 0 {
									v189 = v155
									m.G0 = v15 + int32(432)
									return v189
								} else {
									v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 396, 4)))
									if v156 <= int32(2142468815) {
										if v156 == int32(21728221) {
											v171 = int32(3)
										} else {
											if v156 != int32(2097410348) {
												v171 = v156
											} else {
												v171 = int32(2)
											}
										}
									} else {
										if v156 == int32(2142468816) {
											v171 = int32(4)
										} else {
											if v156 != int32(2142468856) {
												v171 = v156
											} else {
												v171 = int32(5)
											}
										}
									}
									v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 312, 4)))
									v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 188, 4)))
									v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 192, 4)))
									v176 = v171
									v177 = v173
									v178 = v172
									v179 = v174
									v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 84, 4)))
									v184 = F_wc_CryptKey(m, l2, l3, v177, v179, v180, v176, v88, v90, v74, v15+int32(16), int32(0), v178)
									mBase = m.M
									v187 = m.ExcPending
									if v187 != 0 {
										return int32(0)
									} else {
										if v184 != 0 {
											v189 = v184
										} else {
											if v90 != 0 {
												base.MemoryCopy(m, l0, v88, v90)
											} else {
											}
											v189 = v90
										}
										m.G0 = v15 + int32(432)
										return v189
									}
								}
							}
						}
					}
				case 10:
					v72 = v62
					v73 = int32(1)
					v74 = int32(6)
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 164, 4)))
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 160, 4)))
					v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 205, 1))))
					if v77 != 0 {
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 188, 4)))
						v88 = v78
						v89 = v15 + int32(192)
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
						if v73 == int32(0) {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 144, 8))) = int64(0)
							v95, v95__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v15, int32(128), v95, v95__h)
							base.Simd_p_v128_store(m, v15, int32(112), v12, v12__h)
							v100 = int32(96)
							base.Simd_p_v128_store(m, v15, v100, v12, v12__h)
							v102 = int32(4)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 148, 1))) = uint8(v102)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4))) = v15 + int32(84)
							v107 = int32(0)
							v115 = F_GetASN_Items(m, int32(15938436), v15+v100, int32(2), v107, v76, v15+int32(88), v75)
							mBase = m.M
							if v115 != 0 {
								v189 = v115
								m.G0 = v15 + int32(432)
								return v189
							} else {
								v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 104, 4)))
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 108, 4)))
								v176 = v72
								v177 = v116
								v178 = v107
								v179 = v117
								v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 84, 4)))
								v184 = F_wc_CryptKey(m, l2, l3, v177, v179, v180, v176, v88, v90, v74, v15+int32(16), int32(0), v178)
								mBase = m.M
								v187 = m.ExcPending
								if v187 != 0 {
									return int32(0)
								} else {
									if v184 != 0 {
										v189 = v184
									} else {
										if v90 != 0 {
											base.MemoryCopy(m, l0, v88, v90)
										} else {
										}
										v189 = v90
									}
									m.G0 = v15 + int32(432)
									return v189
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = int32(64)
							v121 = v15 + int32(96)
							v122 = int32(0)
							base.MemoryFill(m, v121, v122, int32(336))
							v125 = int32(4)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 232, 1))) = uint8(v125)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 136, 4))) = int32(9)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4))) = int32(15938216)
							v131 = int32(6)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 148, 1))) = uint8(v131)
							v133 = int32(5)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 428, 1))) = uint8(v133)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 392, 4))) = v125
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 308, 4))) = int32(15)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 216, 4))) = v15 + int32(84)
							v142 = int32(12)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 416, 4))) = v15 + v142
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 412, 4))) = v15 + int32(16)
							v155 = F_GetASN_Items(m, int32(15938448), v121, v142, v122, v76, v15+int32(88), v75)
							mBase = m.M
							if v155 != 0 {
								v189 = v155
								m.G0 = v15 + int32(432)
								return v189
							} else {
								v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 396, 4)))
								if v156 <= int32(2142468815) {
									if v156 == int32(21728221) {
										v171 = int32(3)
									} else {
										if v156 != int32(2097410348) {
											v171 = v156
										} else {
											v171 = int32(2)
										}
									}
								} else {
									if v156 == int32(2142468816) {
										v171 = int32(4)
									} else {
										if v156 != int32(2142468856) {
											v171 = v156
										} else {
											v171 = int32(5)
										}
									}
								}
								v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 312, 4)))
								v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 188, 4)))
								v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 192, 4)))
								v176 = v171
								v177 = v173
								v178 = v172
								v179 = v174
								v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 84, 4)))
								v184 = F_wc_CryptKey(m, l2, l3, v177, v179, v180, v176, v88, v90, v74, v15+int32(16), int32(0), v178)
								mBase = m.M
								v187 = m.ExcPending
								if v187 != 0 {
									return int32(0)
								} else {
									if v184 != 0 {
										v189 = v184
									} else {
										if v90 != 0 {
											base.MemoryCopy(m, l0, v88, v90)
										} else {
										}
										v189 = v90
									}
									m.G0 = v15 + int32(432)
									return v189
								}
							}
						}
					} else {
						v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 233, 1))))
						if v81 == int32(0) {
							v189 = int32(-143)
							m.G0 = v15 + int32(432)
							return v189
						} else {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 216, 4)))
							v88 = v85
							v89 = v15 + int32(220)
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
							if v73 == int32(0) {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 144, 8))) = int64(0)
								v95, v95__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v15, int32(128), v95, v95__h)
								base.Simd_p_v128_store(m, v15, int32(112), v12, v12__h)
								v100 = int32(96)
								base.Simd_p_v128_store(m, v15, v100, v12, v12__h)
								v102 = int32(4)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 148, 1))) = uint8(v102)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4))) = v15 + int32(84)
								v107 = int32(0)
								v115 = F_GetASN_Items(m, int32(15938436), v15+v100, int32(2), v107, v76, v15+int32(88), v75)
								mBase = m.M
								if v115 != 0 {
									v189 = v115
									m.G0 = v15 + int32(432)
									return v189
								} else {
									v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 104, 4)))
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 108, 4)))
									v176 = v72
									v177 = v116
									v178 = v107
									v179 = v117
									v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 84, 4)))
									v184 = F_wc_CryptKey(m, l2, l3, v177, v179, v180, v176, v88, v90, v74, v15+int32(16), int32(0), v178)
									mBase = m.M
									v187 = m.ExcPending
									if v187 != 0 {
										return int32(0)
									} else {
										if v184 != 0 {
											v189 = v184
										} else {
											if v90 != 0 {
												base.MemoryCopy(m, l0, v88, v90)
											} else {
											}
											v189 = v90
										}
										m.G0 = v15 + int32(432)
										return v189
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = int32(64)
								v121 = v15 + int32(96)
								v122 = int32(0)
								base.MemoryFill(m, v121, v122, int32(336))
								v125 = int32(4)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 232, 1))) = uint8(v125)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 136, 4))) = int32(9)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4))) = int32(15938216)
								v131 = int32(6)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 148, 1))) = uint8(v131)
								v133 = int32(5)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 428, 1))) = uint8(v133)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 392, 4))) = v125
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 308, 4))) = int32(15)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 216, 4))) = v15 + int32(84)
								v142 = int32(12)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 416, 4))) = v15 + v142
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 412, 4))) = v15 + int32(16)
								v155 = F_GetASN_Items(m, int32(15938448), v121, v142, v122, v76, v15+int32(88), v75)
								mBase = m.M
								if v155 != 0 {
									v189 = v155
									m.G0 = v15 + int32(432)
									return v189
								} else {
									v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 396, 4)))
									if v156 <= int32(2142468815) {
										if v156 == int32(21728221) {
											v171 = int32(3)
										} else {
											if v156 != int32(2097410348) {
												v171 = v156
											} else {
												v171 = int32(2)
											}
										}
									} else {
										if v156 == int32(2142468816) {
											v171 = int32(4)
										} else {
											if v156 != int32(2142468856) {
												v171 = v156
											} else {
												v171 = int32(5)
											}
										}
									}
									v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 312, 4)))
									v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 188, 4)))
									v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 192, 4)))
									v176 = v171
									v177 = v173
									v178 = v172
									v179 = v174
									v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 84, 4)))
									v184 = F_wc_CryptKey(m, l2, l3, v177, v179, v180, v176, v88, v90, v74, v15+int32(16), int32(0), v178)
									mBase = m.M
									v187 = m.ExcPending
									if v187 != 0 {
										return int32(0)
									} else {
										if v184 != 0 {
											v189 = v184
										} else {
											if v90 != 0 {
												base.MemoryCopy(m, l0, v88, v90)
											} else {
											}
											v189 = v90
										}
										m.G0 = v15 + int32(432)
										return v189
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
func F_DeriveEarlySecret(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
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
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	v4 = int32(-173)
	if l0 == int32(0) {
		v47 = v4
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		if v7 == int32(0) {
			v47 = v4
		} else {
			v12 = int32(0)
			v15 = v7 + int32(165)
			v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
			if v20 == int32(5) {
				v23 = int32(7)
			} else {
				v23 = v12
			}
			if v20 == int32(4) {
				v26 = int32(6)
			} else {
				v26 = v23
			}
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4484))), 0, 4)))
			switch v26 - int32(6) {
			case 0:
				v40 = int32(32)
				if v40 != 0 {
					base.MemoryFill(m, v15, int32(0), v40)
				} else {
				}
				v44 = F_wc_HKDF_Extract_ex(m, v26, v12, v12, v15, v40, v7+int32(117), v29, v32)
				mBase = m.M
				v46 = v44
			case 1:
				v40 = int32(48)
				if v40 != 0 {
					base.MemoryFill(m, v15, int32(0), v40)
				} else {
				}
				v44 = F_wc_HKDF_Extract_ex(m, v26, v12, v12, v15, v40, v7+int32(117), v29, v32)
				mBase = m.M
				v46 = v44
			default:
				v46 = int32(-173)
			}
			v47 = v46
		}
	}
	return v47
}
func F_DesRawProcessBlock(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v151 int32
	_ = v151
	var v158 int32
	_ = v158
	var v165 int32
	_ = v165
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v22 = v15
	v23 = v16
	v24 = int32(0)
	for {
		v31 = l2 + v24
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
		v33 = int32(15942992)
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(8))), 0, 4)))
		v37 = int32(28)
		v39 = v32 ^ base.I32_rotl(v22, v37)
		v40 = int32(63)
		v42 = int32(2)
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v39&v40<<(uint(v42)%32))), 0, 4)))
		v47 = int32(15941456)
		v48 = int32(15942480)
		v49 = int32(6)
		v51 = int32(252)
		v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(base.Ui32(v39)>>(uint(v49)%32))&v51)), 0, 4)))
		v57 = int32(15941968)
		v58 = int32(14)
		v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(base.Ui32(v39)>>(uint(v58)%32))&v51)), 0, 4)))
		v65 = int32(22)
		v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(base.Ui32(v39)>>(uint(v65)%32))&v51)), 0, 4)))
		v73 = int32(15943248)
		v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(4))), 0, 4)))
		v77 = v76 ^ v22
		v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+v77&v40<<(uint(v42)%32))), 0, 4)))
		v86 = int32(15942736)
		v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(base.Ui32(v77)>>(uint(v49)%32))&v51)), 0, 4)))
		v95 = int32(15942224)
		v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+int32(base.Ui32(v77)>>(uint(v58)%32))&v51)), 0, 4)))
		v104 = int32(15941712)
		v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+int32(base.Ui32(v77)>>(uint(v65)%32))&v51)), 0, 4)))
		v111 = v45 ^ v23 ^ v54 ^ v63 ^ v70 ^ v83 ^ v92 ^ v101 ^ v110
		v114 = v36 ^ base.I32_rotl(v111, v37)
		v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v114&v40<<(uint(v42)%32))), 0, 4)))
		v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(base.Ui32(v114)>>(uint(v49)%32))&v51)), 0, 4)))
		v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(base.Ui32(v114)>>(uint(v58)%32))&v51)), 0, 4)))
		v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(base.Ui32(v114)>>(uint(v65)%32))&v51)), 0, 4)))
		v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(12))), 0, 4)))
		v145 = v144 ^ v111
		v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+v145&v40<<(uint(v42)%32))), 0, 4)))
		v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(base.Ui32(v145)>>(uint(v49)%32))&v51)), 0, 4)))
		v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+int32(base.Ui32(v145)>>(uint(v58)%32))&v51)), 0, 4)))
		v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+int32(base.Ui32(v145)>>(uint(v65)%32))&v51)), 0, 4)))
		v174 = v22 ^ (v120 ^ v126 ^ v133 ^ v140 ^ v151 ^ v158 ^ v165 ^ v172)
		v176 = v24 + int32(16)
		if v176 != int32(128) {
			v22 = v174
			v23 = v111
			v24 = v176
			continue
		} else {
			break
		}
		break
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v111
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v174
	return
}
func F_dlmalloc(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v70 int32
	_ = v70
	var v94 int32
	_ = v94
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v166 int32
	_ = v166
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v349 int32
	_ = v349
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v372 int32
	_ = v372
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v405 int32
	_ = v405
	var __phi405 int32
	_ = __phi405
	var v407 int32
	_ = v407
	var __phi407 int32
	_ = __phi407
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v457 int32
	_ = v457
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v486 int32
	_ = v486
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v508 int32
	_ = v508
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v533 int32
	_ = v533
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v549 int32
	_ = v549
	var v552 int32
	_ = v552
	var v556 int32
	_ = v556
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v565 int32
	_ = v565
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v577 int32
	_ = v577
	var v579 int32
	_ = v579
	var v583 int32
	_ = v583
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v593 int32
	_ = v593
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v601 int32
	_ = v601
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v613 int32
	_ = v613
	var v620 int32
	_ = v620
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v635 int32
	_ = v635
	var v645 int32
	_ = v645
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v651 int32
	_ = v651
	var v654 int32
	_ = v654
	var v657 int32
	_ = v657
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v666 int32
	_ = v666
	var __phi666 int32
	_ = __phi666
	var v667 int32
	_ = v667
	var __phi667 int32
	_ = __phi667
	var v678 int32
	_ = v678
	var v681 int32
	_ = v681
	var v688 int32
	_ = v688
	var v697 int32
	_ = v697
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v704 int32
	_ = v704
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v721 int32
	_ = v721
	var v724 int32
	_ = v724
	var v725 int32
	_ = v725
	var v733 int32
	_ = v733
	var v735 int32
	_ = v735
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v738 int32
	_ = v738
	var v752 int32
	_ = v752
	var v755 int32
	_ = v755
	var v758 int32
	_ = v758
	var v763 int32
	_ = v763
	var v775 int32
	_ = v775
	var v778 int32
	_ = v778
	var v781 int32
	_ = v781
	var v804 int32
	_ = v804
	var v828 int32
	_ = v828
	var v844 int32
	_ = v844
	var v846 int32
	_ = v846
	var v850 int32
	_ = v850
	var v852 int32
	_ = v852
	var v856 int32
	_ = v856
	var v858 int32
	_ = v858
	var v862 int32
	_ = v862
	var v863 int32
	_ = v863
	var v867 int32
	_ = v867
	var v875 int32
	_ = v875
	var v878 int32
	_ = v878
	var v880 int32
	_ = v880
	var v884 int32
	_ = v884
	var v896 int32
	_ = v896
	var v898 int32
	_ = v898
	var v901 int32
	_ = v901
	var v903 int32
	_ = v903
	var v915 int32
	_ = v915
	var v918 int32
	_ = v918
	var v923 int32
	_ = v923
	var v935 int32
	_ = v935
	var v938 int32
	_ = v938
	var v941 int32
	_ = v941
	var v965 int32
	_ = v965
	var v967 int32
	_ = v967
	var v970 int32
	_ = v970
	var v974 int32
	_ = v974
	var v976 int32
	_ = v976
	var v984 int32
	_ = v984
	var v990 int32
	_ = v990
	var v992 int32
	_ = v992
	var v994 int32
	_ = v994
	var v995 int32
	_ = v995
	var v1000 int32
	_ = v1000
	var v1001 int32
	_ = v1001
	var v1003 int32
	_ = v1003
	var v1005 int32
	_ = v1005
	var v1007 int32
	_ = v1007
	var v1012 int32
	_ = v1012
	var v1015 int32
	_ = v1015
	var v1016 int32
	_ = v1016
	var v1017 int32
	_ = v1017
	var v1018 int32
	_ = v1018
	var v1021 int32
	_ = v1021
	var v1022 int32
	_ = v1022
	var v1025 int32
	_ = v1025
	var v1033 int32
	_ = v1033
	var v1038 int32
	_ = v1038
	var v1041 int32
	_ = v1041
	var v1042 int32
	_ = v1042
	var v1048 int32
	_ = v1048
	var v1049 int32
	_ = v1049
	var v1058 int32
	_ = v1058
	var v1063 int32
	_ = v1063
	var v1065 int32
	_ = v1065
	var v1072 int32
	_ = v1072
	var v1074 int32
	_ = v1074
	var v1077 int32
	_ = v1077
	var v1082 int32
	_ = v1082
	var v1086 int32
	_ = v1086
	var v1096 int32
	_ = v1096
	var v1099 int32
	_ = v1099
	var v1104 int32
	_ = v1104
	var v1116 int32
	_ = v1116
	var v1119 int32
	_ = v1119
	var v1122 int32
	_ = v1122
	var v1144 int32
	_ = v1144
	var v1145 int32
	_ = v1145
	var v1147 int32
	_ = v1147
	var v1148 int32
	_ = v1148
	var v1150 int32
	_ = v1150
	var v1158 int32
	_ = v1158
	var v1166 int32
	_ = v1166
	var v1170 int32
	_ = v1170
	var v1176 int32
	_ = v1176
	var v1178 int32
	_ = v1178
	var v1179 int32
	_ = v1179
	var v1182 int32
	_ = v1182
	var v1187 int32
	_ = v1187
	var v1190 int32
	_ = v1190
	var v1201 int32
	_ = v1201
	var v1202 int32
	_ = v1202
	var v1205 int32
	_ = v1205
	var v1207 int32
	_ = v1207
	var v1210 int32
	_ = v1210
	var v1215 int32
	_ = v1215
	var v1225 int32
	_ = v1225
	var v1231 int32
	_ = v1231
	var v1245 int32
	_ = v1245
	var v1248 int32
	_ = v1248
	var v1256 int32
	_ = v1256
	var v1262 int32
	_ = v1262
	var v1269 int32
	_ = v1269
	var v1275 int32
	_ = v1275
	var v1276 int32
	_ = v1276
	var v1277 int32
	_ = v1277
	var v1278 int32
	_ = v1278
	var v1279 int32
	_ = v1279
	var v1285 int32
	_ = v1285
	var v1296 int32
	_ = v1296
	var v1302 int32
	_ = v1302
	var v1303 int32
	_ = v1303
	var v1304 int32
	_ = v1304
	var v1305 int32
	_ = v1305
	var v1306 int32
	_ = v1306
	var v1307 int32
	_ = v1307
	var v1315 int32
	_ = v1315
	var v1326 int32
	_ = v1326
	var v1333 int32
	_ = v1333
	var v1344 int32
	_ = v1344
	var v1346 int32
	_ = v1346
	var v1347 int32
	_ = v1347
	var v1355 int32
	_ = v1355
	var v1366 int32
	_ = v1366
	var v1368 int32
	_ = v1368
	var v1369 int32
	_ = v1369
	var v1372 int32
	_ = v1372
	var v1375 int32
	_ = v1375
	var v1376 int32
	_ = v1376
	var v1377 int32
	_ = v1377
	var v1378 int32
	_ = v1378
	var v1379 int32
	_ = v1379
	var v1380 int32
	_ = v1380
	var v1393 int32
	_ = v1393
	var v1397 int32
	_ = v1397
	var v1402 int32
	_ = v1402
	var v1410 int32
	_ = v1410
	var v1411 int64
	_ = v1411
	var v1413 int32
	_ = v1413
	var v1414 int64
	_ = v1414
	var v1430 int32
	_ = v1430
	var v1444 int32
	_ = v1444
	var v1447 int32
	_ = v1447
	var v1451 int32
	_ = v1451
	var v1461 int32
	_ = v1461
	var v1463 int32
	_ = v1463
	var v1467 int32
	_ = v1467
	var v1474 int32
	_ = v1474
	var v1475 int32
	_ = v1475
	var v1483 int32
	_ = v1483
	var v1484 int32
	_ = v1484
	var v1487 int32
	_ = v1487
	var v1490 int32
	_ = v1490
	var v1491 int32
	_ = v1491
	var v1497 int32
	_ = v1497
	var v1498 int32
	_ = v1498
	var v1504 int32
	_ = v1504
	var v1510 int32
	_ = v1510
	var v1511 int32
	_ = v1511
	var v1521 int32
	_ = v1521
	var v1530 int32
	_ = v1530
	var v1532 int32
	_ = v1532
	var v1534 int32
	_ = v1534
	var v1550 int32
	_ = v1550
	var v1552 int32
	_ = v1552
	var v1554 int32
	_ = v1554
	var v1558 int32
	_ = v1558
	var v1565 int32
	_ = v1565
	var v1575 int32
	_ = v1575
	var v1576 int32
	_ = v1576
	var v1595 int32
	_ = v1595
	var v1603 int32
	_ = v1603
	var v1604 int32
	_ = v1604
	var v1605 int32
	_ = v1605
	var v1614 int32
	_ = v1614
	var v1632 int32
	_ = v1632
	var v1634 int32
	_ = v1634
	var v1635 int32
	_ = v1635
	var v1636 int32
	_ = v1636
	var v1637 int32
	_ = v1637
	var v1651 int32
	_ = v1651
	var v1654 int32
	_ = v1654
	var v1656 int32
	_ = v1656
	var v1658 int32
	_ = v1658
	var v1666 int32
	_ = v1666
	var v1667 int32
	_ = v1667
	var v1668 int32
	_ = v1668
	var v1670 int32
	_ = v1670
	var v1674 int32
	_ = v1674
	var v1676 int32
	_ = v1676
	var v1677 int32
	_ = v1677
	var v1683 int32
	_ = v1683
	var v1687 int32
	_ = v1687
	var v1689 int32
	_ = v1689
	var v1690 int32
	_ = v1690
	var v1697 int32
	_ = v1697
	var v1703 int32
	_ = v1703
	var v1704 int32
	_ = v1704
	var v1707 int32
	_ = v1707
	var v1709 int32
	_ = v1709
	var v1711 int32
	_ = v1711
	var v1720 int32
	_ = v1720
	var v1722 int32
	_ = v1722
	var v1725 int32
	_ = v1725
	var v1728 int32
	_ = v1728
	var v1733 int32
	_ = v1733
	var v1734 int32
	_ = v1734
	var v1735 int32
	_ = v1735
	var __phi1735 int32
	_ = __phi1735
	var v1740 int32
	_ = v1740
	var __phi1740 int32
	_ = __phi1740
	var v1749 int32
	_ = v1749
	var v1752 int32
	_ = v1752
	var v1760 int32
	_ = v1760
	var v1770 int32
	_ = v1770
	var v1772 int32
	_ = v1772
	var v1773 int32
	_ = v1773
	var v1778 int32
	_ = v1778
	var v1780 int32
	_ = v1780
	var v1785 int32
	_ = v1785
	var v1792 int32
	_ = v1792
	var v1795 int32
	_ = v1795
	var v1812 int32
	_ = v1812
	var v1813 int32
	_ = v1813
	var v1817 int32
	_ = v1817
	var v1820 int32
	_ = v1820
	var v1821 int32
	_ = v1821
	var v1840 int32
	_ = v1840
	var v1842 int32
	_ = v1842
	var v1846 int32
	_ = v1846
	var v1853 int32
	_ = v1853
	var v1854 int32
	_ = v1854
	var v1862 int32
	_ = v1862
	var v1863 int32
	_ = v1863
	var v1866 int32
	_ = v1866
	var v1869 int32
	_ = v1869
	var v1870 int32
	_ = v1870
	var v1876 int32
	_ = v1876
	var v1877 int32
	_ = v1877
	var v1883 int32
	_ = v1883
	var v1889 int32
	_ = v1889
	var v1890 int32
	_ = v1890
	var v1901 int32
	_ = v1901
	var v1909 int32
	_ = v1909
	var v1911 int32
	_ = v1911
	var v1913 int32
	_ = v1913
	var v1931 int32
	_ = v1931
	var v1933 int32
	_ = v1933
	var v1934 int32
	_ = v1934
	var v1938 int32
	_ = v1938
	var v1946 int32
	_ = v1946
	var v1956 int32
	_ = v1956
	var v1957 int32
	_ = v1957
	var v1964 int32
	_ = v1964
	var v1997 int32
	_ = v1997
	var v2002 int32
	_ = v2002
	var v2015 int32
	_ = v2015
	var v2017 int32
	_ = v2017
	var v2018 int32
	_ = v2018
	var v2026 int32
	_ = v2026
	var v2028 int32
	_ = v2028
	var v2035 int32
	_ = v2035
	var v2038 int32
	_ = v2038
	var v2045 int32
	_ = v2045
	var v2048 int32
	_ = v2048
	var v2052 int32
	_ = v2052
	var v2053 int32
	_ = v2053
	var v2057 int32
	_ = v2057
	var v2071 int32
	_ = v2071
	var v2073 int32
	_ = v2073
	var v2077 int32
	_ = v2077
	var v2084 int32
	_ = v2084
	var v2085 int32
	_ = v2085
	var v2093 int32
	_ = v2093
	var v2094 int32
	_ = v2094
	var v2097 int32
	_ = v2097
	var v2100 int32
	_ = v2100
	var v2101 int32
	_ = v2101
	var v2107 int32
	_ = v2107
	var v2108 int32
	_ = v2108
	var v2114 int32
	_ = v2114
	var v2120 int32
	_ = v2120
	var v2121 int32
	_ = v2121
	var v2131 int32
	_ = v2131
	var v2140 int32
	_ = v2140
	var v2142 int32
	_ = v2142
	var v2160 int32
	_ = v2160
	var v2162 int32
	_ = v2162
	var v2164 int32
	_ = v2164
	var v2166 int32
	_ = v2166
	var v2175 int32
	_ = v2175
	var v2185 int32
	_ = v2185
	var v2186 int32
	_ = v2186
	var v2193 int32
	_ = v2193
	var v2215 int32
	_ = v2215
	var v2228 int32
	_ = v2228
	var v2230 int32
	_ = v2230
	var v2231 int32
	_ = v2231
	var v2241 int32
	_ = v2241
	var v2248 int32
	_ = v2248
	var v2251 int32
	_ = v2251
	var v2260 int32
	_ = v2260
	var v2264 int32
	_ = v2264
	var v2265 int32
	_ = v2265
	var v2269 int32
	_ = v2269
	var v2281 int32
	_ = v2281
	var v2283 int32
	_ = v2283
	var v2287 int32
	_ = v2287
	var v2294 int32
	_ = v2294
	var v2295 int32
	_ = v2295
	var v2314 int32
	_ = v2314
	var v2326 int32
	_ = v2326
	var v2330 int32
	_ = v2330
	v2 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771380, 0, 4)))
	if v18 == v2 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v21 = int32(0)
	v24 = base.AtomicRmwXchg32(m, v21, int32(18771880), int32(1))
	if v24 == v21 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18771848, 0, 1))))
	if v110&int32(2) == int32(0) {
		goto L18
	} else {
		goto L19
	}
L4:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771380, 0, 4)))
	if v70 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L5:
	;
	v29 = int32(1)
	goto L6
L6:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771880, 0, 4)))
	if v41 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v44 = int32(0)
	v47 = base.AtomicRmwXchg32(m, v44, int32(18771880), int32(1))
	if v47 == v44 {
		goto L4
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	if v29&int32(63) == int32(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L10
L12:
	;
	F_sched_yield(m)
	mBase = m.M
	goto L14
L13:
	;
	goto L14
L14:
	;
	v29 = v29 + int32(1)
	goto L6
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771400, 0, 4))) = int32(2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18771392, 0, 8))) = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18771384, 0, 8))) = int64(281474976776192)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18771848, 0, 8))) = int64(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771380, 0, 4))) = (v15+int32(8))&int32(-16) ^ int32(1431655768)
	goto L17
L16:
	;
	goto L17
L17:
	;
	v94 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18771880), int32(0), 4))), uint32(v94))
	goto L3
L18:
	;
	if base.Ui32(l0) <= base.Ui32(int32(236)) {
		goto L40
	} else {
		goto L41
	}
L19:
	;
	v115 = int32(0)
	v118 = base.AtomicRmwXchg32(m, v115, int32(18771852), int32(1))
	if v118 == v115 {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v123 = int32(1)
	goto L21
L21:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771852, 0, 4)))
	if v135 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v138 = int32(0)
	v141 = base.AtomicRmwXchg32(m, v138, int32(18771852), int32(1))
	if v141 == v138 {
		goto L18
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	if v123&int32(63) == int32(0) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	goto L25
L27:
	;
	F_sched_yield(m)
	mBase = m.M
	goto L29
L28:
	;
	goto L29
L29:
	;
	v123 = v123 + int32(1)
	goto L21
L30:
	;
	v2326 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18771848, 0, 1))))
	if v2326&int32(2) != 0 {
		goto L474
	} else {
		goto L475
	}
L31:
	;
	if v386 == int32(0) {
		goto L447
	} else {
		goto L448
	}
L32:
	;
	if v648 == int32(0) {
		v2045 = v430
		goto L406
	} else {
		goto L407
	}
L33:
	;
	if base.Ui32(int32(2147483646)) < base.Ui32(v850) {
		goto L244
	} else {
		goto L245
	}
L34:
	;
	v1077 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18771880), int32(0), 4))), uint32(v1077))
	v1082 = v1072
	v1086 = v1074
	goto L33
L35:
	;
	v1063 = int32(18771848)
	v1065 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771848, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771848, 0, 4))) = v1065 | int32(4)
	v1072 = int32(-1)
	v1074 = v1058
	goto L34
L36:
	;
	if v1015 != int32(-1) {
		v1072 = v1015
		v1074 = v1012
		goto L34
	} else {
		goto L241
	}
L37:
	;
	v2002 = int32(0)
	goto L32
L38:
	;
	v2215 = int32(0)
	goto L31
L39:
	;
	v697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771412, 0, 4)))
	if base.Ui32(v688) <= base.Ui32(v697) {
		goto L149
	} else {
		goto L150
	}
L40:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771404, 0, 4)))
	if base.Ui32(l0) < base.Ui32(int32(11)) {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	goto L42
L42:
	;
	if base.Ui32(int32(-65)) < base.Ui32(l0) {
		v688 = int32(-1)
		goto L39
	} else {
		goto L93
	}
L43:
	;
	v174 = int32(16)
	goto L45
L44:
	;
	v174 = (l0 + int32(19)) & int32(496)
	goto L45
L45:
	;
	v175 = int32(3)
	v176 = int32(base.Ui32(v174) >> (uint(v175) % 32))
	v177 = int32(base.Ui32(v166) >> (uint(v176) % 32))
	if v177&v175 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v180 = int32(1)
	v184 = v177&v180 | v176 ^ v180
	v186 = v184 << (uint(int32(3)) % 32)
	v188 = v186 + int32(18771444)
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 18771452, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 8, 4)))
	if v188 == v190 {
		goto L50
	} else {
		goto L51
	}
L47:
	;
	goto L48
L48:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771412, 0, 4)))
	if base.Ui32(v174) <= base.Ui32(v212) {
		v688 = v174
		goto L39
	} else {
		goto L53
	}
L49:
	;
	v201 = int32(3)
	v202 = v184 << (uint(v201) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 4, 4))) = v202 | v201
	v206 = v189 + v202
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 4, 4))) = v207 | int32(1)
	v2314 = v189 + int32(8)
	goto L30
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771404, 0, 4))) = v166 & base.I32_rotl(int32(-2), v184)
	goto L49
L51:
	;
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 8, 4))) = v190
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 12, 4))) = v188
	goto L49
L53:
	;
	if v177 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v215 = int32(2)
	v216 = v215 << (uint(v176) % 32)
	v220 = v177 << (uint(v176) % 32) & (v216 | (int32(0) - v216))
	v221 = int32(1)
	v225 = (v220 - v221) & (v220 ^ int32(-1))
	v229 = int32(base.Ui32(v225)>>(uint(int32(12))%32)) & int32(16)
	v230 = int32(base.Ui32(v225) >> (uint(v229) % 32))
	v234 = int32(base.Ui32(v230)>>(uint(int32(5))%32)) & int32(8)
	v236 = int32(base.Ui32(v230) >> (uint(v234) % 32))
	v240 = int32(base.Ui32(v236)>>(uint(v215)%32)) & int32(4)
	v242 = int32(base.Ui32(v236) >> (uint(v240) % 32))
	v246 = int32(base.Ui32(v242)>>(uint(v221)%32)) & v215
	v248 = int32(base.Ui32(v242) >> (uint(v246) % 32))
	v252 = int32(base.Ui32(v248)>>(uint(v221)%32)) & v221
	v255 = v234 | v229 | v240 | v246 | v252 + int32(base.Ui32(v248)>>(uint(v252)%32))
	v257 = v255 << (uint(int32(3)) % 32)
	v259 = v257 + int32(18771444)
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 18771452, 4)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 8, 4)))
	if v259 == v261 {
		goto L58
	} else {
		goto L59
	}
L55:
	;
	goto L56
L56:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771408, 0, 4)))
	if v315 == int32(0) {
		v688 = v174
		goto L39
	} else {
		goto L68
	}
L57:
	;
	v271 = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 4, 4))) = v174 | v271
	v275 = v255 << (uint(v271) % 32)
	v277 = v275 - v174
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260+v275)), 0, 4))) = v277
	v279 = v260 + v174
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 4, 4))) = v277 | int32(1)
	if v212 != 0 {
		goto L61
	} else {
		goto L62
	}
L58:
	;
	v266 = v166 & base.I32_rotl(int32(-2), v255)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771404, 0, 4))) = v266
	v270 = v266
	goto L57
L59:
	;
	goto L60
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 8, 4))) = v261
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 12, 4))) = v259
	v270 = v166
	goto L57
L61:
	;
	v286 = v212&int32(-8) + int32(18771444)
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771424, 0, 4)))
	v292 = int32(1) << (uint(int32(base.Ui32(v212)>>(uint(int32(3))%32))) % 32)
	if v270&v292 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L62:
	;
	goto L63
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771424, 0, 4))) = v279
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771412, 0, 4))) = v277
	v2314 = v260 + int32(8)
	goto L30
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 12, 4))) = v288
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 8, 4))) = v288
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 12, 4))) = v286
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 8, 4))) = v300
	goto L63
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771404, 0, 4))) = v292 | v270
	v300 = v286
	goto L64
L66:
	;
	goto L67
L67:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 8, 4)))
	v300 = v299
	goto L64
L68:
	;
	v318 = int32(1)
	v322 = (v315 - v318) & (v315 ^ int32(-1))
	v326 = int32(base.Ui32(v322)>>(uint(int32(12))%32)) & int32(16)
	v327 = int32(base.Ui32(v322) >> (uint(v326) % 32))
	v331 = int32(base.Ui32(v327)>>(uint(int32(5))%32)) & int32(8)
	v333 = int32(base.Ui32(v327) >> (uint(v331) % 32))
	v334 = int32(2)
	v337 = int32(base.Ui32(v333)>>(uint(v334)%32)) & int32(4)
	v339 = int32(base.Ui32(v333) >> (uint(v337) % 32))
	v343 = int32(base.Ui32(v339)>>(uint(v318)%32)) & v334
	v345 = int32(base.Ui32(v339) >> (uint(v343) % 32))
	v349 = int32(base.Ui32(v345)>>(uint(v318)%32)) & v318
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v331|v326|v337|v343|v349+int32(base.Ui32(v345)>>(uint(v349)%32)))<<(uint(v334)%32))), 18771708, 4)))
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 4, 4)))
	v360 = v356&int32(-8) - v174
	v362 = v355
	v363 = v355
	goto L69
L69:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 16, 4)))
	if v372 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L70:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 24, 4)))
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 12, 4)))
	if v362 != v387 {
		goto L82
	} else {
		goto L83
	}
L71:
	;
	goto L70
L72:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 20, 4)))
	if v375 == int32(0) {
		goto L71
	} else {
		goto L75
	}
L73:
	;
	v378 = v372
	goto L74
L74:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 4, 4)))
	v382 = v379&int32(-8) - v174
	v383 = base.B2i32(base.Ui32(v382) < base.Ui32(v360))
	if base.Ui32(v382) < base.Ui32(v360) {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	v378 = v375
	goto L74
L76:
	;
	v384 = v382
	goto L78
L77:
	;
	v384 = v360
	goto L78
L78:
	;
	if base.Ui32(v382) < base.Ui32(v360) {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v385 = v378
	goto L81
L80:
	;
	v385 = v362
	goto L81
L81:
	;
	v360 = v384
	v362 = v385
	v363 = v378
	goto L69
L82:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 12, 4))) = v387
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 8, 4))) = v389
	v2215 = v387
	goto L31
L83:
	;
	goto L84
L84:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 20, 4)))
	if v392 != 0 {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v400 = v392
	v401 = v362 + int32(20)
	goto L87
L86:
	;
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 16, 4)))
	if v395 == int32(0) {
		goto L38
	} else {
		goto L88
	}
L87:
	;
	__phi405 = v400
	__phi407 = v401
	v405 = __phi405
	v407 = __phi407
	goto L89
L88:
	;
	v400 = v395
	v401 = v362 + int32(16)
	goto L87
L89:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 20, 4)))
	if v416 != 0 {
		__phi405 = v416
		__phi407 = v405 + int32(20)
		v405 = __phi405
		v407 = __phi407
		goto L89
	} else {
		goto L91
	}
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 4))) = int32(0)
	v2215 = v405
	goto L31
L91:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 16, 4)))
	if v419 != 0 {
		__phi405 = v419
		__phi407 = v405 + int32(16)
		v405 = __phi405
		v407 = __phi407
		goto L89
	} else {
		goto L92
	}
L92:
	;
	goto L90
L93:
	;
	v426 = l0 + int32(19)
	v428 = v426 & int32(-16)
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771408, 0, 4)))
	if v430 == int32(0) {
		v688 = v428
		goto L39
	} else {
		goto L94
	}
L94:
	;
	if base.Ui32(l0) <= base.Ui32(int32(16777196)) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v436 = int32(8)
	v437 = int32(base.Ui32(v426) >> (uint(v436) % 32))
	v440 = int32(16)
	v443 = int32(base.Ui32(v437+int32(1048320))>>(uint(v440)%32)) & v436
	v444 = v437 << (uint(v443) % 32)
	v450 = int32(base.Ui32(v444+int32(520192))>>(uint(v440)%32)) & int32(4)
	v451 = v444 << (uint(v450) % 32)
	v457 = int32(base.Ui32(v451+int32(245760))>>(uint(v440)%32)) & int32(2)
	v463 = int32(base.Ui32(v451<<(uint(v457)%32))>>(uint(int32(15))%32)) - (v450 | v443 | v457)
	v464 = int32(1)
	v477 = v463<<(uint(v464)%32) | int32(base.Ui32(v428)>>(uint(v463+int32(21))%32))&v464 + int32(28)
	goto L97
L96:
	;
	v477 = int32(31)
	goto L97
L97:
	;
	v478 = int32(0)
	v479 = v478 - v428
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477<<(uint(int32(2))%32))), 18771708, 4)))
	if v482 == v478 {
		goto L101
	} else {
		goto L102
	}
L98:
	;
	if v635 == int32(0) {
		v688 = v428
		goto L39
	} else {
		goto L136
	}
L99:
	;
	v608 = v596
	v609 = v597
	v613 = v601
	goto L124
L100:
	;
	if v529|v533 == int32(0) {
		goto L119
	} else {
		goto L120
	}
L101:
	;
	v528 = v479
	v529 = int32(0)
	v533 = v2
	goto L100
L102:
	;
	goto L103
L103:
	;
	v486 = int32(0)
	if v477 != int32(31) {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v494 = int32(25) - int32(base.Ui32(v477)>>(uint(int32(1))%32))
	goto L106
L105:
	;
	v494 = v486
	goto L106
L106:
	;
	v496 = v479
	v497 = v486
	v498 = v428 << (uint(v494) % 32)
	v499 = v482
	v501 = v2
	goto L107
L107:
	;
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 4, 4)))
	v511 = v508&int32(-8) - v428
	if base.Ui32(v496) <= base.Ui32(v511) {
		v514 = v496
		v515 = v501
		goto L109
	} else {
		goto L110
	}
L108:
	;
	v528 = v514
	v529 = v525
	v533 = v515
	goto L100
L109:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 20, 4)))
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499+int32(base.Ui32(v498)>>(uint(int32(29))%32))&int32(4))), 16, 4)))
	if v516 == v522 {
		goto L112
	} else {
		goto L113
	}
L110:
	;
	if v511 != 0 {
		v514 = v511
		v515 = v499
		goto L109
	} else {
		goto L111
	}
L111:
	;
	v596 = int32(0)
	v597 = v499
	v601 = v499
	goto L99
L112:
	;
	v524 = v497
	goto L114
L113:
	;
	v524 = v516
	goto L114
L114:
	;
	if v516 != 0 {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v525 = v524
	goto L117
L116:
	;
	v525 = v497
	goto L117
L117:
	;
	if v522 != 0 {
		v496 = v514
		v497 = v525
		v498 = v498 << (uint(int32(1)) % 32)
		v499 = v522
		v501 = v515
		goto L107
	} else {
		goto L118
	}
L118:
	;
	goto L108
L119:
	;
	v543 = int32(0)
	v545 = int32(2) << (uint(v477) % 32)
	v549 = (v545 | (v543 - v545)) & v430
	if v549 == v543 {
		v688 = v428
		goto L39
	} else {
		goto L122
	}
L120:
	;
	v590 = v529
	v593 = v533
	goto L121
L121:
	;
	if v590 == int32(0) {
		v630 = v528
		v635 = v593
		goto L98
	} else {
		goto L123
	}
L122:
	;
	v552 = int32(1)
	v556 = (v549 - v552) & (v549 ^ int32(-1))
	v560 = int32(base.Ui32(v556)>>(uint(int32(12))%32)) & int32(16)
	v561 = int32(base.Ui32(v556) >> (uint(v560) % 32))
	v565 = int32(base.Ui32(v561)>>(uint(int32(5))%32)) & int32(8)
	v567 = int32(base.Ui32(v561) >> (uint(v565) % 32))
	v568 = int32(2)
	v571 = int32(base.Ui32(v567)>>(uint(v568)%32)) & int32(4)
	v573 = int32(base.Ui32(v567) >> (uint(v571) % 32))
	v577 = int32(base.Ui32(v573)>>(uint(v552)%32)) & v568
	v579 = int32(base.Ui32(v573) >> (uint(v577) % 32))
	v583 = int32(base.Ui32(v579)>>(uint(v552)%32)) & v552
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v565|v560|v571|v577|v583+int32(base.Ui32(v579)>>(uint(v583)%32)))<<(uint(v568)%32))), 18771708, 4)))
	v590 = v589
	v593 = v543
	goto L121
L123:
	;
	v596 = v528
	v597 = v590
	v601 = v593
	goto L99
L124:
	;
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609)), 4, 4)))
	v623 = v620&int32(-8) - v428
	v624 = base.B2i32(base.Ui32(v623) < base.Ui32(v608))
	if base.Ui32(v623) < base.Ui32(v608) {
		goto L126
	} else {
		goto L127
	}
L125:
	;
	v630 = v625
	v635 = v626
	goto L98
L126:
	;
	v625 = v623
	goto L128
L127:
	;
	v625 = v608
	goto L128
L128:
	;
	if base.Ui32(v623) < base.Ui32(v608) {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v626 = v609
	goto L131
L130:
	;
	v626 = v613
	goto L131
L131:
	;
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609)), 16, 4)))
	if v627 != 0 {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v629 = v627
	goto L134
L133:
	;
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609)), 20, 4)))
	v629 = v628
	goto L134
L134:
	;
	if v629 != 0 {
		v608 = v625
		v609 = v629
		v613 = v626
		goto L124
	} else {
		goto L135
	}
L135:
	;
	goto L125
L136:
	;
	v645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771412, 0, 4)))
	if base.Ui32(v645-v428) <= base.Ui32(v630) {
		v688 = v428
		goto L39
	} else {
		goto L137
	}
L137:
	;
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 24, 4)))
	v649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 12, 4)))
	if v635 != v649 {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 12, 4))) = v649
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 8, 4))) = v651
	v2002 = v649
	goto L32
L139:
	;
	goto L140
L140:
	;
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 20, 4)))
	if v654 != 0 {
		goto L141
	} else {
		goto L142
	}
L141:
	;
	v662 = v654
	v663 = v635 + int32(20)
	goto L143
L142:
	;
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 16, 4)))
	if v657 == int32(0) {
		goto L37
	} else {
		goto L144
	}
L143:
	;
	__phi666 = v663
	__phi667 = v662
	v666 = __phi666
	v667 = __phi667
	goto L145
L144:
	;
	v662 = v657
	v663 = v635 + int32(16)
	goto L143
L145:
	;
	v678 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 20, 4)))
	if v678 != 0 {
		__phi666 = v667 + int32(20)
		__phi667 = v678
		v666 = __phi666
		v667 = __phi667
		goto L145
	} else {
		goto L147
	}
L146:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 0, 4))) = int32(0)
	v2002 = v667
	goto L32
L147:
	;
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 16, 4)))
	if v681 != 0 {
		__phi666 = v667 + int32(16)
		__phi667 = v681
		v666 = __phi666
		v667 = __phi667
		goto L145
	} else {
		goto L148
	}
L148:
	;
	goto L146
L149:
	;
	v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771424, 0, 4)))
	v701 = v697 - v688
	if base.Ui32(int32(16)) <= base.Ui32(v701) {
		goto L153
	} else {
		goto L154
	}
L150:
	;
	goto L151
L151:
	;
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771416, 0, 4)))
	if base.Ui32(v688) < base.Ui32(v733) {
		goto L156
	} else {
		goto L157
	}
L152:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771412, 0, 4))) = v725
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771424, 0, 4))) = v724
	v2314 = v700 + int32(8)
	goto L30
L153:
	;
	v704 = v700 + v688
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 4, 4))) = v701 | int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700+v697)), 0, 4))) = v701
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 4, 4))) = v688 | int32(3)
	v724 = v704
	v725 = v701
	goto L152
L154:
	;
	goto L155
L155:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 4, 4))) = v697 | int32(3)
	v716 = v700 + v697
	v717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716)), 4, 4))) = v717 | int32(1)
	v721 = int32(0)
	v724 = v721
	v725 = v721
	goto L152
L156:
	;
	v735 = int32(18771428)
	v736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771428, 0, 4)))
	v737 = v736 + v688
	v738 = v733 - v688
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 4, 4))) = v738 | int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771416, 0, 4))) = v738
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771428, 0, 4))) = v737
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736)), 4, 4))) = v688 | int32(3)
	v2314 = v736 + int32(8)
	goto L30
L157:
	;
	goto L158
L158:
	;
	v752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771380, 0, 4)))
	if v752 == int32(0) {
		goto L159
	} else {
		goto L160
	}
L159:
	;
	v755 = int32(0)
	v758 = base.AtomicRmwXchg32(m, v755, int32(18771880), int32(1))
	if v758 == v755 {
		goto L162
	} else {
		goto L163
	}
L160:
	;
	goto L161
L161:
	;
	v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771388, 0, 4)))
	v846 = v688 + int32(71)
	v850 = (v844 + v846) & (int32(0) - v844)
	if base.Ui32(v850) <= base.Ui32(v688) {
		goto L176
	} else {
		goto L177
	}
L162:
	;
	v804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771380, 0, 4)))
	if v804 == int32(0) {
		goto L173
	} else {
		goto L174
	}
L163:
	;
	v763 = int32(1)
	goto L164
L164:
	;
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771880, 0, 4)))
	if v775 == int32(0) {
		goto L166
	} else {
		goto L167
	}
L166:
	;
	v778 = int32(0)
	v781 = base.AtomicRmwXchg32(m, v778, int32(18771880), int32(1))
	if v781 == v778 {
		goto L162
	} else {
		goto L169
	}
L167:
	;
	goto L168
L168:
	;
	if v763&int32(63) == int32(0) {
		goto L170
	} else {
		goto L171
	}
L169:
	;
	goto L168
L170:
	;
	F_sched_yield(m)
	mBase = m.M
	goto L172
L171:
	;
	goto L172
L172:
	;
	v763 = v763 + int32(1)
	goto L164
L173:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771400, 0, 4))) = int32(2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18771392, 0, 8))) = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18771384, 0, 8))) = int64(281474976776192)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18771848, 0, 8))) = int64(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771380, 0, 4))) = (v15+int32(12))&int32(-16) ^ int32(1431655768)
	goto L175
L174:
	;
	goto L175
L175:
	;
	v828 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18771880), int32(0), 4))), uint32(v828))
	goto L161
L176:
	;
	v852 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v852)), 0, 4))) = int32(48)
	v2314 = int32(0)
	goto L30
L177:
	;
	goto L178
L178:
	;
	v856 = int32(0)
	v858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771844, 0, 4)))
	if v858 == v856 {
		goto L179
	} else {
		goto L180
	}
L179:
	;
	v875 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18771848, 0, 1))))
	if v875&int32(4) != 0 {
		v1082 = int32(-1)
		v1086 = v856
		goto L33
	} else {
		goto L182
	}
L180:
	;
	v862 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771836, 0, 4)))
	v863 = v862 + v850
	if base.B2i32(base.Ui32(v862) < base.Ui32(v863))&base.B2i32(base.Ui32(v863) <= base.Ui32(v858)) != 0 {
		goto L179
	} else {
		goto L181
	}
L181:
	;
	v867 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v867)), 0, 4))) = int32(48)
	v2314 = int32(0)
	goto L30
L182:
	;
	v878 = int32(0)
	v880 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771428, 0, 4)))
	if v880 == v878 {
		v903 = v878
		goto L183
	} else {
		goto L184
	}
L183:
	;
	v915 = int32(0)
	v918 = base.AtomicRmwXchg32(m, v915, int32(18771880), int32(1))
	if v918 == v915 {
		goto L192
	} else {
		goto L193
	}
L184:
	;
	v884 = int32(18771856)
	goto L185
L185:
	;
	v896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v884)), 0, 4)))
	if base.Ui32(v896) <= base.Ui32(v880) {
		goto L187
	} else {
		goto L188
	}
L186:
	;
	v903 = int32(0)
	goto L183
L187:
	;
	v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v884)), 4, 4)))
	if base.Ui32(v880) < base.Ui32(v896+v898) {
		v903 = v884
		goto L183
	} else {
		goto L190
	}
L188:
	;
	goto L189
L189:
	;
	v901 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v884)), 8, 4)))
	if v901 != 0 {
		v884 = v901
		goto L185
	} else {
		goto L191
	}
L190:
	;
	goto L189
L191:
	;
	goto L186
L192:
	;
	if v903 == int32(0) {
		goto L204
	} else {
		goto L205
	}
L193:
	;
	v923 = int32(1)
	goto L194
L194:
	;
	v935 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771880, 0, 4)))
	if v935 == int32(0) {
		goto L196
	} else {
		goto L197
	}
L196:
	;
	v938 = int32(0)
	v941 = base.AtomicRmwXchg32(m, v938, int32(18771880), int32(1))
	if v941 == v938 {
		goto L192
	} else {
		goto L199
	}
L197:
	;
	goto L198
L198:
	;
	if v923&int32(63) == int32(0) {
		goto L200
	} else {
		goto L201
	}
L199:
	;
	goto L198
L200:
	;
	F_sched_yield(m)
	mBase = m.M
	goto L202
L201:
	;
	goto L202
L202:
	;
	v923 = v923 + int32(1)
	goto L194
L203:
	;
	if base.Ui32(v688+int32(72)) <= base.Ui32(v1025) {
		goto L229
	} else {
		goto L230
	}
L204:
	;
	v965 = int32(0)
	v967 = F_sbrk(m, v965)
	mBase = m.M
	v970 = m.ExcPending
	if v970 != 0 {
		goto L207
	} else {
		goto L208
	}
L205:
	;
	goto L206
L206:
	;
	v1003 = int32(0)
	v1005 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771388, 0, 4)))
	v1007 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771416, 0, 4)))
	v1012 = (v1005 + (v846 - v1007)) & (v1003 - v1005)
	if base.Ui32(int32(2147483646)) < base.Ui32(v1012) {
		v1058 = v1003
		goto L35
	} else {
		goto L226
	}
L207:
	;
	return int32(0)
L208:
	;
	if v967 == int32(-1) {
		v1058 = v965
		goto L35
	} else {
		goto L209
	}
L209:
	;
	v974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771384, 0, 4)))
	v976 = v974 - int32(1)
	if v976&v967 != 0 {
		goto L210
	} else {
		goto L211
	}
L210:
	;
	v984 = v850 - v967 + (v976+v967)&(int32(0)-v974)
	goto L212
L211:
	;
	v984 = v850
	goto L212
L212:
	;
	if base.Ui32(v984) <= base.Ui32(v688) {
		goto L213
	} else {
		goto L214
	}
L213:
	;
	v1058 = int32(0)
	goto L35
L214:
	;
	goto L215
L215:
	;
	if base.Ui32(int32(2147483646)) < base.Ui32(v984) {
		goto L216
	} else {
		goto L217
	}
L216:
	;
	v1058 = int32(0)
	goto L35
L217:
	;
	goto L218
L218:
	;
	v990 = int32(0)
	v992 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771844, 0, 4)))
	if v992 != 0 {
		goto L219
	} else {
		goto L220
	}
L219:
	;
	v994 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771836, 0, 4)))
	v995 = v994 + v984
	if base.Ui32(v995) <= base.Ui32(v994) {
		v1058 = v990
		goto L35
	} else {
		goto L222
	}
L220:
	;
	goto L221
L221:
	;
	v1000 = F_sbrk(m, v984)
	mBase = m.M
	v1001 = m.ExcPending
	if v1001 != 0 {
		goto L207
	} else {
		goto L224
	}
L222:
	;
	if base.Ui32(v992) < base.Ui32(v995) {
		v1058 = v990
		goto L35
	} else {
		goto L223
	}
L223:
	;
	goto L221
L224:
	;
	if v1000 != v967 {
		v1021 = v1000
		v1022 = v990
		v1025 = v984
		goto L203
	} else {
		goto L225
	}
L225:
	;
	v1072 = v967
	v1074 = v984
	goto L34
L226:
	;
	v1015 = F_sbrk(m, v1012)
	mBase = m.M
	v1016 = m.ExcPending
	if v1016 != 0 {
		goto L207
	} else {
		goto L227
	}
L227:
	;
	v1017 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v903)), 0, 4)))
	v1018 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v903)), 4, 4)))
	if v1015 == v1017+v1018 {
		goto L36
	} else {
		goto L228
	}
L228:
	;
	v1021 = v1015
	v1022 = v1003
	v1025 = v1012
	goto L203
L229:
	;
	if v1021 != int32(-1) {
		v1072 = v1021
		v1074 = v1025
		goto L34
	} else {
		goto L240
	}
L230:
	;
	if v1021 == int32(-1) {
		goto L229
	} else {
		goto L231
	}
L231:
	;
	v1033 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771388, 0, 4)))
	v1038 = (v1033 + (v846 - v1025)) & (int32(0) - v1033)
	if base.Ui32(int32(2147483646)) < base.Ui32(v1038) {
		goto L232
	} else {
		goto L233
	}
L232:
	;
	v1072 = v1021
	v1074 = v1025
	goto L34
L233:
	;
	goto L234
L234:
	;
	v1041 = F_sbrk(m, v1038)
	mBase = m.M
	v1042 = m.ExcPending
	if v1042 != 0 {
		goto L207
	} else {
		goto L235
	}
L235:
	;
	if v1041 != int32(-1) {
		goto L236
	} else {
		goto L237
	}
L236:
	;
	v1072 = v1021
	v1074 = v1038 + v1025
	goto L34
L237:
	;
	goto L238
L238:
	;
	v1048 = F_sbrk(m, int32(0)-v1025)
	mBase = m.M
	v1049 = m.ExcPending
	if v1049 != 0 {
		goto L207
	} else {
		goto L239
	}
L239:
	;
	v1058 = int32(0)
	goto L35
L240:
	;
	v1058 = v1022
	goto L35
L241:
	;
	v1058 = v1012
	goto L35
L242:
	;
	v1997 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1997)), 0, 4))) = int32(48)
	v2314 = int32(0)
	goto L30
L243:
	;
	v1176 = int32(18771836)
	v1178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771836, 0, 4)))
	v1179 = v1178 + v1170
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771836, 0, 4))) = v1179
	v1182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771840, 0, 4)))
	if base.Ui32(v1182) < base.Ui32(v1179) {
		goto L265
	} else {
		goto L266
	}
L244:
	;
	if v1082 == int32(-1) {
		goto L242
	} else {
		goto L264
	}
L245:
	;
	if v1082 != int32(-1) {
		goto L244
	} else {
		goto L246
	}
L246:
	;
	v1096 = int32(0)
	v1099 = base.AtomicRmwXchg32(m, v1096, int32(18771880), int32(1))
	if v1099 == v1096 {
		goto L247
	} else {
		goto L248
	}
L247:
	;
	v1144 = F_sbrk(m, v850)
	mBase = m.M
	v1145 = m.ExcPending
	if v1145 != 0 {
		goto L207
	} else {
		goto L258
	}
L248:
	;
	v1104 = int32(1)
	goto L249
L249:
	;
	v1116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771880, 0, 4)))
	if v1116 == int32(0) {
		goto L251
	} else {
		goto L252
	}
L251:
	;
	v1119 = int32(0)
	v1122 = base.AtomicRmwXchg32(m, v1119, int32(18771880), int32(1))
	if v1122 == v1119 {
		goto L247
	} else {
		goto L254
	}
L252:
	;
	goto L253
L253:
	;
	if v1104&int32(63) == int32(0) {
		goto L255
	} else {
		goto L256
	}
L254:
	;
	goto L253
L255:
	;
	F_sched_yield(m)
	mBase = m.M
	goto L257
L256:
	;
	goto L257
L257:
	;
	v1104 = v1104 + int32(1)
	goto L249
L258:
	;
	v1147 = F_sbrk(m, int32(0))
	mBase = m.M
	v1148 = m.ExcPending
	if v1148 != 0 {
		goto L207
	} else {
		goto L259
	}
L259:
	;
	v1150 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18771880), int32(0), 4))), uint32(v1150))
	if v1144 == int32(-1) {
		goto L242
	} else {
		goto L260
	}
L260:
	;
	if v1147 == int32(-1) {
		goto L242
	} else {
		goto L261
	}
L261:
	;
	if base.Ui32(v1147) <= base.Ui32(v1144) {
		goto L242
	} else {
		goto L262
	}
L262:
	;
	v1158 = v1147 - v1144
	if base.Ui32(v688+int32(56)) < base.Ui32(v1158) {
		v1166 = v1144
		v1170 = v1158
		goto L243
	} else {
		goto L263
	}
L263:
	;
	goto L242
L264:
	;
	v1166 = v1082
	v1170 = v1086
	goto L243
L265:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771840, 0, 4))) = v1179
	goto L267
L266:
	;
	goto L267
L267:
	;
	v1187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771428, 0, 4)))
	if v1187 != 0 {
		goto L272
	} else {
		goto L273
	}
L268:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 0, 4))) = v1166
	v1651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 4, 4))) = v1651 + v1170
	v1654 = int32(-8)
	v1656 = int32(15)
	v1658 = v1166 + (v1654-v1166)&v1656
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1658)), 4, 4))) = v688 | int32(3)
	v1666 = v1344 + (v1654-v1344)&v1656
	v1667 = v688 + v1658
	v1668 = v1666 - v1667
	v1670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771428, 0, 4)))
	if v1670 == v1666 {
		goto L341
	} else {
		goto L342
	}
L269:
	;
	v1632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771416, 0, 4)))
	if base.Ui32(v1632) <= base.Ui32(v688) {
		goto L242
	} else {
		goto L339
	}
L270:
	;
	v1326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771420, 0, 4)))
	if base.Ui32(v1166) < base.Ui32(v1326) {
		goto L291
	} else {
		goto L292
	}
L271:
	;
	if base.Ui32(v1166) <= base.Ui32(v1187) {
		goto L270
	} else {
		goto L288
	}
L272:
	;
	v1190 = int32(18771856)
	goto L275
L273:
	;
	goto L274
L274:
	;
	v1207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771420, 0, 4)))
	if base.Ui32(v1207) <= base.Ui32(v1166) {
		goto L279
	} else {
		goto L280
	}
L275:
	;
	v1201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1190)), 0, 4)))
	v1202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1190)), 4, 4)))
	if v1166 == v1201+v1202 {
		goto L271
	} else {
		goto L277
	}
L276:
	;
	goto L270
L277:
	;
	v1205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1190)), 8, 4)))
	if v1205 != 0 {
		v1190 = v1205
		goto L275
	} else {
		goto L278
	}
L278:
	;
	goto L276
L279:
	;
	v1210 = v1207
	goto L281
L280:
	;
	v1210 = int32(0)
	goto L281
L281:
	;
	if v1210 == int32(0) {
		goto L282
	} else {
		goto L283
	}
L282:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771420, 0, 4))) = v1166
	goto L284
L283:
	;
	goto L284
L284:
	;
	v1215 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771860, 0, 4))) = v1170
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771856, 0, 4))) = v1166
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771436, 0, 4))) = int32(-1)
	v1225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771380, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771440, 0, 4))) = v1225
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771868, 0, 4))) = v1215
	v1231 = v1215
	goto L285
L285:
	;
	v1245 = v1231 + int32(18771452)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1231+int32(18771464))), 0, 4))) = v1245
	v1248 = v1231 + int32(18771444)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245)), 0, 4))) = v1248
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1231+int32(18771456))), 0, 4))) = v1248
	v1256 = v1231 + int32(18771460)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1231+int32(18771472))), 0, 4))) = v1256
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1256)), 0, 4))) = v1245
	v1262 = v1231 + int32(18771468)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1231+int32(18771480))), 0, 4))) = v1262
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 0, 4))) = v1256
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1231+int32(18771476))), 0, 4))) = v1262
	v1269 = v1231 + int32(32)
	if v1269 != int32(256) {
		v1231 = v1269
		goto L285
	} else {
		goto L287
	}
L286:
	;
	v1275 = (int32(-8) - v1166) & int32(15)
	v1276 = v1166 + v1275
	v1277 = int32(56)
	v1278 = v1170 - v1277
	v1279 = v1278 - v1275
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1276)), 4, 4))) = v1279 | int32(1)
	v1285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771396, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771432, 0, 4))) = v1285
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771416, 0, 4))) = v1279
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771428, 0, 4))) = v1276
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1166+v1278)), 4, 4))) = v1277
	goto L269
L287:
	;
	goto L286
L288:
	;
	if base.Ui32(v1187) < base.Ui32(v1201) {
		goto L270
	} else {
		goto L289
	}
L289:
	;
	v1296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1190)), 12, 4)))
	if v1296&int32(8) != 0 {
		goto L270
	} else {
		goto L290
	}
L290:
	;
	v1302 = (int32(-8) - v1187) & int32(15)
	v1303 = v1187 + v1302
	v1304 = int32(18771416)
	v1305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771416, 0, 4)))
	v1306 = v1305 + v1170
	v1307 = v1306 - v1302
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1303)), 4, 4))) = v1307 | int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1190)), 4, 4))) = v1202 + v1170
	v1315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771396, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771432, 0, 4))) = v1315
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771416, 0, 4))) = v1307
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771428, 0, 4))) = v1303
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1187+v1306)), 4, 4))) = int32(56)
	goto L269
L291:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771420, 0, 4))) = v1166
	goto L293
L292:
	;
	goto L293
L293:
	;
	v1333 = int32(18771856)
	goto L295
L294:
	;
	v1355 = int32(18771856)
	goto L302
L295:
	;
	v1344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 0, 4)))
	if v1166+v1170 != v1344 {
		goto L297
	} else {
		goto L298
	}
L296:
	;
	v1347 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 12, 1))))
	if v1347&int32(8) == int32(0) {
		goto L268
	} else {
		goto L301
	}
L297:
	;
	v1346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 8, 4)))
	if v1346 != 0 {
		v1333 = v1346
		goto L295
	} else {
		goto L300
	}
L298:
	;
	goto L299
L299:
	;
	goto L296
L300:
	;
	goto L294
L301:
	;
	goto L294
L302:
	;
	v1366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1355)), 0, 4)))
	if base.Ui32(v1366) <= base.Ui32(v1187) {
		goto L305
	} else {
		goto L306
	}
L303:
	;
	v1375 = int32(15)
	v1376 = (int32(-8) - v1166) & v1375
	v1377 = v1166 + v1376
	v1378 = int32(56)
	v1379 = v1170 - v1378
	v1380 = v1379 - v1376
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1377)), 4, 4))) = v1380 | int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1166+v1379)), 4, 4))) = v1378
	v1393 = v1369 + (int32(55)-v1369)&v1375 - int32(63)
	if base.Ui32(v1393) < base.Ui32(v1187+int32(16)) {
		goto L309
	} else {
		goto L310
	}
L304:
	;
	goto L303
L305:
	;
	v1368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1355)), 4, 4)))
	v1369 = v1366 + v1368
	if base.Ui32(v1187) < base.Ui32(v1369) {
		goto L304
	} else {
		goto L308
	}
L306:
	;
	goto L307
L307:
	;
	v1372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1355)), 8, 4)))
	v1355 = v1372
	goto L302
L308:
	;
	goto L307
L309:
	;
	v1397 = v1187
	goto L311
L310:
	;
	v1397 = v1393
	goto L311
L311:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1397)), 4, 4))) = int32(35)
	v1402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771396, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771432, 0, 4))) = v1402
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771416, 0, 4))) = v1380
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771428, 0, 4))) = v1377
	v1410 = int32(18771864)
	v1411 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18771864, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1397+int32(16))), 0, 8))) = v1411
	v1413 = int32(18771856)
	v1414 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18771856, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1397)), 8, 8))) = v1414
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771864, 0, 4))) = v1397 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771860, 0, 4))) = v1170
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771856, 0, 4))) = v1166
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771868, 0, 4))) = int32(0)
	v1430 = v1397 + int32(36)
	goto L312
L312:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1430)), 0, 4))) = int32(7)
	v1444 = v1430 + int32(4)
	if base.Ui32(v1444) < base.Ui32(v1369) {
		v1430 = v1444
		goto L312
	} else {
		goto L314
	}
L313:
	;
	if v1187 == v1397 {
		goto L269
	} else {
		goto L315
	}
L314:
	;
	goto L313
L315:
	;
	v1447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1397)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1397)), 4, 4))) = v1447 & int32(-2)
	v1451 = v1397 - v1187
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1397)), 0, 4))) = v1451
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1187)), 4, 4))) = v1451 | int32(1)
	if base.Ui32(v1451) <= base.Ui32(int32(255)) {
		goto L317
	} else {
		goto L318
	}
L316:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1614+v1187)), 0, 4))) = v1605
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1187+v1604)), 0, 4))) = v1603
	goto L269
L317:
	;
	v1461 = v1451&int32(-8) + int32(18771444)
	v1463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771404, 0, 4)))
	v1467 = int32(1) << (uint(int32(base.Ui32(v1451)>>(uint(int32(3))%32))) % 32)
	if v1463&v1467 == int32(0) {
		goto L321
	} else {
		goto L322
	}
L318:
	;
	goto L319
L319:
	;
	if base.Ui32(v1451) <= base.Ui32(int32(16777215)) {
		goto L324
	} else {
		goto L325
	}
L320:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1475)), 12, 4))) = v1187
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1461)), 8, 4))) = v1187
	v1603 = v1461
	v1604 = int32(12)
	v1605 = v1475
	v1614 = int32(8)
	goto L316
L321:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771404, 0, 4))) = v1467 | v1463
	v1475 = v1461
	goto L320
L322:
	;
	goto L323
L323:
	;
	v1474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1461)), 8, 4)))
	v1475 = v1474
	goto L320
L324:
	;
	v1483 = int32(8)
	v1484 = int32(base.Ui32(v1451) >> (uint(v1483) % 32))
	v1487 = int32(16)
	v1490 = int32(base.Ui32(v1484+int32(1048320))>>(uint(v1487)%32)) & v1483
	v1491 = v1484 << (uint(v1490) % 32)
	v1497 = int32(base.Ui32(v1491+int32(520192))>>(uint(v1487)%32)) & int32(4)
	v1498 = v1491 << (uint(v1497) % 32)
	v1504 = int32(base.Ui32(v1498+int32(245760))>>(uint(v1487)%32)) & int32(2)
	v1510 = int32(base.Ui32(v1498<<(uint(v1504)%32))>>(uint(int32(15))%32)) - (v1490 | v1497 | v1504)
	v1511 = int32(1)
	v1521 = v1510<<(uint(v1511)%32) | int32(base.Ui32(v1451)>>(uint(v1510+int32(21))%32))&v1511 + int32(28)
	goto L326
L325:
	;
	v1521 = int32(31)
	goto L326
L326:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1187)), 28, 4))) = v1521
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1187)), 16, 8))) = int64(0)
	v1530 = v1521<<(uint(int32(2))%32) + int32(18771708)
	v1532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771408, 0, 4)))
	v1534 = int32(1) << (uint(v1521) % 32)
	if v1532&v1534 == int32(0) {
		goto L329
	} else {
		goto L330
	}
L327:
	;
	v1595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1558)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1558)), 8, 4))) = v1187
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1595)), 12, 4))) = v1187
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1187)), 8, 4))) = v1595
	v1603 = int32(0)
	v1604 = int32(24)
	v1605 = v1558
	v1614 = int32(12)
	goto L316
L328:
	;
	v1603 = v1187
	v1604 = int32(8)
	v1605 = v1187
	v1614 = int32(12)
	goto L316
L329:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1530)), 0, 4))) = v1187
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771408, 0, 4))) = v1532 | v1534
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1187)), 24, 4))) = v1530
	goto L328
L330:
	;
	goto L331
L331:
	;
	if v1521 != int32(31) {
		goto L332
	} else {
		goto L333
	}
L332:
	;
	v1550 = int32(25) - int32(base.Ui32(v1521)>>(uint(int32(1))%32))
	goto L334
L333:
	;
	v1550 = int32(0)
	goto L334
L334:
	;
	v1552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1530)), 0, 4)))
	v1554 = v1451 << (uint(v1550) % 32)
	v1558 = v1552
	goto L335
L335:
	;
	v1565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1558)), 4, 4)))
	if v1565&int32(-8) == v1451 {
		goto L327
	} else {
		goto L337
	}
L336:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1575+int32(16))), 0, 4))) = v1187
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1187)), 24, 4))) = v1558
	goto L328
L337:
	;
	v1575 = v1558 + int32(base.Ui32(v1554)>>(uint(int32(29))%32))&int32(4)
	v1576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1575)), 16, 4)))
	if v1576 != 0 {
		v1554 = v1554 << (uint(int32(1)) % 32)
		v1558 = v1576
		goto L335
	} else {
		goto L338
	}
L338:
	;
	goto L336
L339:
	;
	v1634 = int32(18771428)
	v1635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771428, 0, 4)))
	v1636 = v1635 + v688
	v1637 = v1632 - v688
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1636)), 4, 4))) = v1637 | int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771416, 0, 4))) = v1637
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771428, 0, 4))) = v1636
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1635)), 4, 4))) = v688 | int32(3)
	v2314 = v1635 + int32(8)
	goto L30
L340:
	;
	v2314 = v1658 + int32(8)
	goto L30
L341:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771428, 0, 4))) = v1667
	v1674 = int32(18771416)
	v1676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771416, 0, 4)))
	v1677 = v1676 + v1668
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771416, 0, 4))) = v1677
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1667)), 4, 4))) = v1677 | int32(1)
	goto L340
L342:
	;
	goto L343
L343:
	;
	v1683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771424, 0, 4)))
	if v1683 == v1666 {
		goto L344
	} else {
		goto L345
	}
L344:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771424, 0, 4))) = v1667
	v1687 = int32(18771412)
	v1689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771412, 0, 4)))
	v1690 = v1689 + v1668
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771412, 0, 4))) = v1690
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1667)), 4, 4))) = v1690 | int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1667+v1690)), 0, 4))) = v1690
	goto L340
L345:
	;
	goto L346
L346:
	;
	v1697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1666)), 4, 4)))
	if v1697&int32(3) == int32(1) {
		goto L347
	} else {
		goto L348
	}
L347:
	;
	v1703 = v1697 & int32(-8)
	v1704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1666)), 12, 4)))
	if base.Ui32(v1697) <= base.Ui32(int32(255)) {
		goto L351
	} else {
		goto L352
	}
L348:
	;
	v1817 = v1668
	v1820 = v1697
	v1821 = v1666
	goto L349
L349:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1821)), 4, 4))) = v1820 & int32(-2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1667+v1817)), 0, 4))) = v1817
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1667)), 4, 4))) = v1817 | int32(1)
	if base.Ui32(v1817) <= base.Ui32(int32(255)) {
		goto L385
	} else {
		goto L386
	}
L350:
	;
	v1812 = v1666 + v1703
	v1813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1812)), 4, 4)))
	v1817 = v1668 + v1703
	v1820 = v1813
	v1821 = v1812
	goto L349
L351:
	;
	v1707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1666)), 8, 4)))
	if v1707 == v1704 {
		goto L354
	} else {
		goto L355
	}
L352:
	;
	goto L353
L353:
	;
	v1720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1666)), 24, 4)))
	if v1704 != v1666 {
		goto L358
	} else {
		goto L359
	}
L354:
	;
	v1709 = int32(18771404)
	v1711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771404, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771404, 0, 4))) = v1711 & base.I32_rotl(int32(-2), int32(base.Ui32(v1697)>>(uint(int32(3))%32)))
	goto L350
L355:
	;
	goto L356
L356:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1704)), 8, 4))) = v1707
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1707)), 12, 4))) = v1704
	goto L350
L357:
	;
	if v1720 == int32(0) {
		goto L350
	} else {
		goto L370
	}
L358:
	;
	v1722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1666)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1722)), 12, 4))) = v1704
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1704)), 8, 4))) = v1722
	v1760 = v1704
	goto L357
L359:
	;
	goto L360
L360:
	;
	v1725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1666)), 20, 4)))
	if v1725 != 0 {
		goto L362
	} else {
		goto L363
	}
L361:
	;
	v1760 = int32(0)
	goto L357
L362:
	;
	v1733 = v1725
	v1734 = v1666 + int32(20)
	goto L364
L363:
	;
	v1728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1666)), 16, 4)))
	if v1728 == int32(0) {
		goto L361
	} else {
		goto L365
	}
L364:
	;
	__phi1735 = v1734
	__phi1740 = v1733
	v1735 = __phi1735
	v1740 = __phi1740
	goto L366
L365:
	;
	v1733 = v1728
	v1734 = v1666 + int32(16)
	goto L364
L366:
	;
	v1749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1740)), 20, 4)))
	if v1749 != 0 {
		__phi1735 = v1740 + int32(20)
		__phi1740 = v1749
		v1735 = __phi1735
		v1740 = __phi1740
		goto L366
	} else {
		goto L368
	}
L367:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1735)), 0, 4))) = int32(0)
	v1760 = v1740
	goto L357
L368:
	;
	v1752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1740)), 16, 4)))
	if v1752 != 0 {
		__phi1735 = v1740 + int32(16)
		__phi1740 = v1752
		v1735 = __phi1735
		v1740 = __phi1740
		goto L366
	} else {
		goto L369
	}
L369:
	;
	goto L367
L370:
	;
	v1770 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1666)), 28, 4)))
	v1772 = v1770 << (uint(int32(2)) % 32)
	v1773 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1772)), 18771708, 4)))
	if v1773 == v1666 {
		goto L372
	} else {
		goto L373
	}
L371:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1760)), 24, 4))) = v1720
	v1792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1666)), 16, 4)))
	if v1792 != 0 {
		goto L381
	} else {
		goto L382
	}
L372:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1772+int32(18771708))), 0, 4))) = v1760
	if v1760 != 0 {
		goto L371
	} else {
		goto L375
	}
L373:
	;
	goto L374
L374:
	;
	v1785 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1720)), 16, 4)))
	if v1666 == v1785 {
		goto L377
	} else {
		goto L378
	}
L375:
	;
	v1778 = int32(18771408)
	v1780 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771408, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771408, 0, 4))) = v1780 & base.I32_rotl(int32(-2), v1770)
	goto L350
L376:
	;
	if v1760 == int32(0) {
		goto L350
	} else {
		goto L380
	}
L377:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1720)), 16, 4))) = v1760
	goto L376
L378:
	;
	goto L379
L379:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1720)), 20, 4))) = v1760
	goto L376
L380:
	;
	goto L371
L381:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1760)), 16, 4))) = v1792
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1792)), 24, 4))) = v1760
	goto L383
L382:
	;
	goto L383
L383:
	;
	v1795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1666)), 20, 4)))
	if v1795 == int32(0) {
		goto L350
	} else {
		goto L384
	}
L384:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1760)), 20, 4))) = v1795
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1795)), 24, 4))) = v1760
	goto L350
L385:
	;
	v1840 = v1817&int32(-8) + int32(18771444)
	v1842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771404, 0, 4)))
	v1846 = int32(1) << (uint(int32(base.Ui32(v1817)>>(uint(int32(3))%32))) % 32)
	if v1842&v1846 == int32(0) {
		goto L389
	} else {
		goto L390
	}
L386:
	;
	goto L387
L387:
	;
	if base.Ui32(v1817) <= base.Ui32(int32(16777215)) {
		goto L392
	} else {
		goto L393
	}
L388:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1854)), 12, 4))) = v1667
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1840)), 8, 4))) = v1667
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1667)), 12, 4))) = v1840
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1667)), 8, 4))) = v1854
	goto L340
L389:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771404, 0, 4))) = v1846 | v1842
	v1854 = v1840
	goto L388
L390:
	;
	goto L391
L391:
	;
	v1853 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1840)), 8, 4)))
	v1854 = v1853
	goto L388
L392:
	;
	v1862 = int32(8)
	v1863 = int32(base.Ui32(v1817) >> (uint(v1862) % 32))
	v1866 = int32(16)
	v1869 = int32(base.Ui32(v1863+int32(1048320))>>(uint(v1866)%32)) & v1862
	v1870 = v1863 << (uint(v1869) % 32)
	v1876 = int32(base.Ui32(v1870+int32(520192))>>(uint(v1866)%32)) & int32(4)
	v1877 = v1870 << (uint(v1876) % 32)
	v1883 = int32(base.Ui32(v1877+int32(245760))>>(uint(v1866)%32)) & int32(2)
	v1889 = int32(base.Ui32(v1877<<(uint(v1883)%32))>>(uint(int32(15))%32)) - (v1869 | v1876 | v1883)
	v1890 = int32(1)
	v1901 = v1889<<(uint(v1890)%32) | int32(base.Ui32(v1817)>>(uint(v1889+int32(21))%32))&v1890 + int32(28)
	goto L394
L393:
	;
	v1901 = int32(31)
	goto L394
L394:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1667)), 28, 4))) = v1901
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1667)), 16, 8))) = int64(0)
	v1909 = v1901<<(uint(int32(2))%32) + int32(18771708)
	v1911 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771408, 0, 4)))
	v1913 = int32(1) << (uint(v1901) % 32)
	if v1911&v1913 == int32(0) {
		goto L395
	} else {
		goto L396
	}
L395:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1909)), 0, 4))) = v1667
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771408, 0, 4))) = v1911 | v1913
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1667)), 24, 4))) = v1909
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1667)), 8, 4))) = v1667
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1667)), 12, 4))) = v1667
	goto L340
L396:
	;
	goto L397
L397:
	;
	if v1901 != int32(31) {
		goto L398
	} else {
		goto L399
	}
L398:
	;
	v1931 = int32(25) - int32(base.Ui32(v1901)>>(uint(int32(1))%32))
	goto L400
L399:
	;
	v1931 = int32(0)
	goto L400
L400:
	;
	v1933 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1909)), 0, 4)))
	v1934 = v1933
	v1938 = v1817 << (uint(v1931) % 32)
	goto L402
L401:
	;
	v1964 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1934)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1964)), 12, 4))) = v1667
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1934)), 8, 4))) = v1667
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1667)), 24, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1667)), 12, 4))) = v1934
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1667)), 8, 4))) = v1964
	goto L340
L402:
	;
	v1946 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1934)), 4, 4)))
	if v1946&int32(-8) == v1817 {
		goto L401
	} else {
		goto L404
	}
L403:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1956+int32(16))), 0, 4))) = v1667
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1667)), 24, 4))) = v1934
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1667)), 12, 4))) = v1667
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1667)), 8, 4))) = v1667
	goto L340
L404:
	;
	v1956 = v1934 + int32(base.Ui32(v1938)>>(uint(int32(29))%32))&int32(4)
	v1957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1956)), 16, 4)))
	if v1957 != 0 {
		v1934 = v1957
		v1938 = v1938 << (uint(int32(1)) % 32)
		goto L402
	} else {
		goto L405
	}
L405:
	;
	goto L403
L406:
	;
	if base.Ui32(v630) <= base.Ui32(int32(15)) {
		goto L423
	} else {
		goto L424
	}
L407:
	;
	v2015 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 28, 4)))
	v2017 = v2015 << (uint(int32(2)) % 32)
	v2018 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2017)), 18771708, 4)))
	if v2018 == v635 {
		goto L409
	} else {
		goto L410
	}
L408:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2002)), 24, 4))) = v648
	v2035 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 16, 4)))
	if v2035 != 0 {
		goto L418
	} else {
		goto L419
	}
L409:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2017+int32(18771708))), 0, 4))) = v2002
	if v2002 != 0 {
		goto L408
	} else {
		goto L412
	}
L410:
	;
	goto L411
L411:
	;
	v2028 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 16, 4)))
	if v635 == v2028 {
		goto L414
	} else {
		goto L415
	}
L412:
	;
	v2026 = v430 & base.I32_rotl(int32(-2), v2015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771408, 0, 4))) = v2026
	v2045 = v2026
	goto L406
L413:
	;
	if v2002 == int32(0) {
		v2045 = v430
		goto L406
	} else {
		goto L417
	}
L414:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 16, 4))) = v2002
	goto L413
L415:
	;
	goto L416
L416:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 20, 4))) = v2002
	goto L413
L417:
	;
	goto L408
L418:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2002)), 16, 4))) = v2035
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2035)), 24, 4))) = v2002
	goto L420
L419:
	;
	goto L420
L420:
	;
	v2038 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 20, 4)))
	if v2038 == int32(0) {
		v2045 = v430
		goto L406
	} else {
		goto L421
	}
L421:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2002)), 20, 4))) = v2038
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2038)), 24, 4))) = v2002
	v2045 = v430
	goto L406
L422:
	;
	v2314 = v635 + int32(8)
	goto L30
L423:
	;
	v2048 = v630 | v428
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 4, 4))) = v2048 | int32(3)
	v2052 = v2048 + v635
	v2053 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2052)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2052)), 4, 4))) = v2053 | int32(1)
	goto L422
L424:
	;
	goto L425
L425:
	;
	v2057 = v428 + v635
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2057)), 4, 4))) = v630 | int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 4, 4))) = v428 | int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630+v2057)), 0, 4))) = v630
	if base.Ui32(v630) <= base.Ui32(int32(255)) {
		goto L426
	} else {
		goto L427
	}
L426:
	;
	v2071 = v630&int32(-8) + int32(18771444)
	v2073 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771404, 0, 4)))
	v2077 = int32(1) << (uint(int32(base.Ui32(v630)>>(uint(int32(3))%32))) % 32)
	if v2073&v2077 == int32(0) {
		goto L430
	} else {
		goto L431
	}
L427:
	;
	goto L428
L428:
	;
	if base.Ui32(v630) <= base.Ui32(int32(16777215)) {
		goto L433
	} else {
		goto L434
	}
L429:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2085)), 12, 4))) = v2057
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2071)), 8, 4))) = v2057
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2057)), 12, 4))) = v2071
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2057)), 8, 4))) = v2085
	goto L422
L430:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771404, 0, 4))) = v2077 | v2073
	v2085 = v2071
	goto L429
L431:
	;
	goto L432
L432:
	;
	v2084 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2071)), 8, 4)))
	v2085 = v2084
	goto L429
L433:
	;
	v2093 = int32(8)
	v2094 = int32(base.Ui32(v630) >> (uint(v2093) % 32))
	v2097 = int32(16)
	v2100 = int32(base.Ui32(v2094+int32(1048320))>>(uint(v2097)%32)) & v2093
	v2101 = v2094 << (uint(v2100) % 32)
	v2107 = int32(base.Ui32(v2101+int32(520192))>>(uint(v2097)%32)) & int32(4)
	v2108 = v2101 << (uint(v2107) % 32)
	v2114 = int32(base.Ui32(v2108+int32(245760))>>(uint(v2097)%32)) & int32(2)
	v2120 = int32(base.Ui32(v2108<<(uint(v2114)%32))>>(uint(int32(15))%32)) - (v2100 | v2107 | v2114)
	v2121 = int32(1)
	v2131 = v2120<<(uint(v2121)%32) | int32(base.Ui32(v630)>>(uint(v2120+int32(21))%32))&v2121 + int32(28)
	goto L435
L434:
	;
	v2131 = int32(31)
	goto L435
L435:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2057)), 28, 4))) = v2131
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2057)), 16, 8))) = int64(0)
	v2140 = v2131<<(uint(int32(2))%32) + int32(18771708)
	v2142 = int32(1) << (uint(v2131) % 32)
	if v2045&v2142 == int32(0) {
		goto L436
	} else {
		goto L437
	}
L436:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2140)), 0, 4))) = v2057
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771408, 0, 4))) = v2142 | v2045
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2057)), 24, 4))) = v2140
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2057)), 8, 4))) = v2057
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2057)), 12, 4))) = v2057
	goto L422
L437:
	;
	goto L438
L438:
	;
	if v2131 != int32(31) {
		goto L439
	} else {
		goto L440
	}
L439:
	;
	v2160 = int32(25) - int32(base.Ui32(v2131)>>(uint(int32(1))%32))
	goto L441
L440:
	;
	v2160 = int32(0)
	goto L441
L441:
	;
	v2162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2140)), 0, 4)))
	v2164 = v630 << (uint(v2160) % 32)
	v2166 = v2162
	goto L443
L442:
	;
	v2193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2166)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2193)), 12, 4))) = v2057
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2166)), 8, 4))) = v2057
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2057)), 24, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2057)), 12, 4))) = v2166
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2057)), 8, 4))) = v2193
	goto L422
L443:
	;
	v2175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2166)), 4, 4)))
	if v2175&int32(-8) == v630 {
		goto L442
	} else {
		goto L445
	}
L444:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2185+int32(16))), 0, 4))) = v2057
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2057)), 24, 4))) = v2166
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2057)), 12, 4))) = v2057
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2057)), 8, 4))) = v2057
	goto L422
L445:
	;
	v2185 = v2166 + int32(base.Ui32(v2164)>>(uint(int32(29))%32))&int32(4)
	v2186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2185)), 16, 4)))
	if v2186 != 0 {
		v2164 = v2164 << (uint(int32(1)) % 32)
		v2166 = v2186
		goto L443
	} else {
		goto L446
	}
L446:
	;
	goto L444
L447:
	;
	if base.Ui32(v360) <= base.Ui32(int32(15)) {
		goto L464
	} else {
		goto L465
	}
L448:
	;
	v2228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 28, 4)))
	v2230 = v2228 << (uint(int32(2)) % 32)
	v2231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2230)), 18771708, 4)))
	if v2231 == v362 {
		goto L450
	} else {
		goto L451
	}
L449:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2215)), 24, 4))) = v386
	v2248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 16, 4)))
	if v2248 != 0 {
		goto L459
	} else {
		goto L460
	}
L450:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2230+int32(18771708))), 0, 4))) = v2215
	if v2215 != 0 {
		goto L449
	} else {
		goto L453
	}
L451:
	;
	goto L452
L452:
	;
	v2241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 16, 4)))
	if v362 == v2241 {
		goto L455
	} else {
		goto L456
	}
L453:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771408, 0, 4))) = v315 & base.I32_rotl(int32(-2), v2228)
	goto L447
L454:
	;
	if v2215 == int32(0) {
		goto L447
	} else {
		goto L458
	}
L455:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 16, 4))) = v2215
	goto L454
L456:
	;
	goto L457
L457:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 20, 4))) = v2215
	goto L454
L458:
	;
	goto L449
L459:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2215)), 16, 4))) = v2248
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2248)), 24, 4))) = v2215
	goto L461
L460:
	;
	goto L461
L461:
	;
	v2251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 20, 4)))
	if v2251 == int32(0) {
		goto L447
	} else {
		goto L462
	}
L462:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2215)), 20, 4))) = v2251
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2251)), 24, 4))) = v2215
	goto L447
L463:
	;
	v2314 = v362 + int32(8)
	goto L30
L464:
	;
	v2260 = v360 | v174
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 4, 4))) = v2260 | int32(3)
	v2264 = v2260 + v362
	v2265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2264)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2264)), 4, 4))) = v2265 | int32(1)
	goto L463
L465:
	;
	goto L466
L466:
	;
	v2269 = v362 + v174
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2269)), 4, 4))) = v360 | int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 4, 4))) = v174 | int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360+v2269)), 0, 4))) = v360
	if v212 != 0 {
		goto L467
	} else {
		goto L468
	}
L467:
	;
	v2281 = v212&int32(-8) + int32(18771444)
	v2283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771424, 0, 4)))
	v2287 = int32(1) << (uint(int32(base.Ui32(v212)>>(uint(int32(3))%32))) % 32)
	if v2287&v166 == int32(0) {
		goto L471
	} else {
		goto L472
	}
L468:
	;
	goto L469
L469:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771424, 0, 4))) = v2269
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771412, 0, 4))) = v360
	goto L463
L470:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2295)), 12, 4))) = v2283
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2281)), 8, 4))) = v2283
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2283)), 12, 4))) = v2281
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2283)), 8, 4))) = v2295
	goto L469
L471:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771404, 0, 4))) = v2287 | v166
	v2295 = v2281
	goto L470
L472:
	;
	goto L473
L473:
	;
	v2294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2281)), 8, 4)))
	v2295 = v2294
	goto L470
L474:
	;
	v2330 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18771852), int32(0), 4))), uint32(v2330))
	goto L476
L475:
	;
	goto L476
L476:
	;
	m.G0 = v15 + int32(16)
	return v2314
}
func F_do_add(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v209 int32
	_ = v209
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v345 int32
	_ = v345
	var v351 int32
	_ = v351
	var v357 int32
	_ = v357
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v378, v378__h uint64
	_, _ = v378, v378__h
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v390 int32
	_ = v390
	var v394 int32
	_ = v394
	var v398 int32
	_ = v398
	var v407 int32
	_ = v407
	v4 = int32(0)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v4 < v17 {
		v20 = int32(8)
	} else {
		v20 = v4
	}
	v23 = base.I32_div_s(v20+v17, int32(9))
	v25 = int32(0)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v25 < v26 {
		v29 = int32(8)
	} else {
		v29 = v25
	}
	v32 = base.I32_div_s(v29+v26, int32(9))
	v35 = int32(0)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v35 < v36 {
		v39 = int32(8)
	} else {
		v39 = v35
	}
	v42 = base.I32_div_s(v39+v36, int32(9))
	v44 = int32(0)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v44 < v45 {
		v48 = int32(8)
	} else {
		v48 = v44
	}
	v51 = base.I32_div_s(v48+v45, int32(9))
	if v32 < v23 {
		v53 = v23
	} else {
		v53 = v32
	}
	if v51 < v42 {
		v54 = v42
	} else {
		v54 = v51
	}
	if v32 < v23 {
		v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
		v66 = v57
	} else {
		if v23 < v32 {
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
			v66 = v60
		} else {
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
			v66 = v62 + v64
		}
	}
	if int32(999999999) <= v66 {
		v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = int32(0)
		v74 = v53 + int32(1)
	} else {
		v74 = v53
	}
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v77 = base.B2i32(v74+v54 <= v75)
	if v77 == int32(0) {
		if v75 < v74 {
			v317 = int32(65535)
			v319 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))) = uint8(v319)
			v327 = v75*int32(9)&v317 - v319
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v327
			v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
			v331 = v327 & v317
			if v331 == v319 {
			} else {
				v334 = int32(9)
				v335 = base.I32_div_u_s(v331, v334)
				v338 = v327 - v335*v334
				if v338&int32(65535) != 0 {
					v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338&int32(65535)<<(uint(int32(2))%32))), 16035024, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 0, 4))) = v345 - int32(1)
					v351 = v329 + int32(4)
				} else {
					v351 = v329
				}
				if base.Ui32(v327&int32(65535)) < base.Ui32(int32(9)) {
				} else {
					v357 = v335 - int32(1)
					if base.Ui32(v357) < base.Ui32(int32(3)) {
						v386 = v351
						v390 = v335
						v394 = v386
						v398 = v390
						for {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 4))) = int32(999999999)
							v407 = v398 - int32(1)
							if v407&int32(65535) != 0 {
								v394 = v394 + int32(4)
								v398 = v407
								continue
							} else {
								break
							}
							break
						}
					} else {
						v363 = v357&int32(65535) + int32(1)
						v365 = v363 & int32(131068)
						v373 = v351
						v375 = v365
						for {
							v378, v378__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
							base.Simd_p_v128_store(m, v373, int32(0), v378, v378__h)
							v384 = v375 - int32(4)
							if v384 != 0 {
								v373 = v373 + int32(16)
								v375 = v384
								continue
							} else {
								break
							}
							break
						}
						if v365 == v363 {
						} else {
							v386 = v351 + v365<<(uint(int32(2))%32)
							v390 = v335 - v365
							v394 = v386
							v398 = v390
							for {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 4))) = int32(999999999)
								v407 = v398 - int32(1)
								if v407&int32(65535) != 0 {
									v394 = v394 + int32(4)
									v398 = v407
									continue
								} else {
									break
								}
								break
							}
						}
					}
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v319
			return int32(2)
		} else {
			v83 = v75 - v74
			v84 = int32(1)
			v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))) = uint8(v85)
			v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v74 * int32(9)
			if v87 < v88 {
				v93 = v88
			} else {
				v93 = v87
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v93
			v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
			if v77 == int32(0) {
				v101 = v83 * int32(9)
				if v101 < v93 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v101
				} else {
				}
				if v32 < v74 {
					v105 = v32
				} else {
					v105 = v74
				}
				if v23 < v74 {
					v107 = v23
				} else {
					v107 = v74
				}
				if v51 < v83 {
					v109 = v51
				} else {
					v109 = v83
				}
				if v42 < v83 {
					v111 = v42
				} else {
					v111 = v83
				}
				v112 = v111
				v113 = v107
				v114 = v105
				v115 = v109
			} else {
				v112 = v42
				v113 = v23
				v114 = v32
				v115 = v51
			}
			if v115 < v112 {
				v121 = int32(2)
				v122 = v115 << (uint(v121) % 32)
				v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v131 = v128 + v113<<(uint(v121)%32)
				if v114 < v113 {
					v139 = v113 - v114
				} else {
					v139 = int32(0)
				}
				v165 = v131 + v112<<(uint(v121)%32)
				v166 = v131 + v122
				v170 = v122 + (v123 + v114<<(uint(v121)%32))
				v171 = v128 + v139<<(uint(int32(2))%32)
			} else {
				v143 = int32(2)
				v144 = v112 << (uint(v143) % 32)
				v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				v153 = v150 + v114<<(uint(v143)%32)
				if v113 < v114 {
					v161 = v114 - v113
				} else {
					v161 = int32(0)
				}
				v165 = v153 + v115<<(uint(v143)%32)
				v166 = v153 + v144
				v170 = v144 + (v145 + v113<<(uint(v143)%32))
				v171 = v150 + v161<<(uint(int32(2))%32)
			}
			v172 = v83<<(uint(int32(2))%32) + (v74<<(uint(int32(2))%32) + v97)
			if base.Ui32(v166) < base.Ui32(v165) {
				v176 = v172
				v177 = v165
				for {
					v188 = int32(4)
					v189 = v176 - v188
					v191 = v177 - v188
					v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 4))) = v192
					if base.Ui32(v166) < base.Ui32(v191) {
						v176 = v189
						v177 = v191
						continue
					} else {
						break
					}
					break
				}
				v197 = v189
				v198 = v191
			} else {
				v197 = v172
				v198 = v165
			}
			v209 = int32(0)
			if base.Ui32(v171) < base.Ui32(v198) {
				v215 = v197
				v216 = v198
				v217 = v209
				v218 = v170 - int32(4)
				for {
					v227 = int32(4)
					v228 = v215 - v227
					v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4)))
					v231 = v216 - v227
					v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4)))
					v234 = v229 + (v232 + v217)
					v238 = base.B2i32(int32(999999999) < v234)
					if int32(999999999) < v234 {
						v239 = v234 - int32(1000000000)
					} else {
						v239 = v234
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 4))) = v239
					if base.Ui32(v171) < base.Ui32(v231) {
						v215 = v228
						v216 = v231
						v217 = v238
						v218 = v218 - int32(4)
						continue
					} else {
						break
					}
					break
				}
				v246 = v228
				v248 = v238
			} else {
				v246 = v197
				v248 = v209
			}
			v260 = base.B2i32(v114 < v113)
			if v114 < v113 {
				v261 = v113 - v114
			} else {
				v261 = v114 - v113
			}
			v263 = v261 << (uint(int32(2)) % 32)
			if int32(0) < v263 {
				if v114 < v113 {
					v266 = l0
				} else {
					v266 = l1
				}
				v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 16, 4)))
				v271 = v246
				v272 = v267 + v263
				v273 = v248
				for {
					v283 = int32(4)
					v284 = v271 - v283
					v286 = v272 - v283
					v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 4)))
					v288 = v287 + v273
					v292 = base.B2i32(int32(999999999) < v288)
					if int32(999999999) < v288 {
						v293 = v288 - int32(1000000000)
					} else {
						v293 = v288
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4))) = v293
					if base.Ui32(v267) < base.Ui32(v286) {
						v271 = v284
						v272 = v286
						v273 = v292
						continue
					} else {
						break
					}
					break
				}
				v298 = v284
				v300 = v292
			} else {
				v298 = v246
				v300 = v248
			}
			if v300 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298-int32(4))), 0, 4))) = int32(1)
			} else {
			}
			return v84
		}
	} else {
		v83 = v54
		v84 = v4
		v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))) = uint8(v85)
		v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v74 * int32(9)
		if v87 < v88 {
			v93 = v88
		} else {
			v93 = v87
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v93
		v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
		if v77 == int32(0) {
			v101 = v83 * int32(9)
			if v101 < v93 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v101
			} else {
			}
			if v32 < v74 {
				v105 = v32
			} else {
				v105 = v74
			}
			if v23 < v74 {
				v107 = v23
			} else {
				v107 = v74
			}
			if v51 < v83 {
				v109 = v51
			} else {
				v109 = v83
			}
			if v42 < v83 {
				v111 = v42
			} else {
				v111 = v83
			}
			v112 = v111
			v113 = v107
			v114 = v105
			v115 = v109
		} else {
			v112 = v42
			v113 = v23
			v114 = v32
			v115 = v51
		}
		if v115 < v112 {
			v121 = int32(2)
			v122 = v115 << (uint(v121) % 32)
			v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			v131 = v128 + v113<<(uint(v121)%32)
			if v114 < v113 {
				v139 = v113 - v114
			} else {
				v139 = int32(0)
			}
			v165 = v131 + v112<<(uint(v121)%32)
			v166 = v131 + v122
			v170 = v122 + (v123 + v114<<(uint(v121)%32))
			v171 = v128 + v139<<(uint(int32(2))%32)
		} else {
			v143 = int32(2)
			v144 = v112 << (uint(v143) % 32)
			v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			v153 = v150 + v114<<(uint(v143)%32)
			if v113 < v114 {
				v161 = v114 - v113
			} else {
				v161 = int32(0)
			}
			v165 = v153 + v115<<(uint(v143)%32)
			v166 = v153 + v144
			v170 = v144 + (v145 + v113<<(uint(v143)%32))
			v171 = v150 + v161<<(uint(int32(2))%32)
		}
		v172 = v83<<(uint(int32(2))%32) + (v74<<(uint(int32(2))%32) + v97)
		if base.Ui32(v166) < base.Ui32(v165) {
			v176 = v172
			v177 = v165
			for {
				v188 = int32(4)
				v189 = v176 - v188
				v191 = v177 - v188
				v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 4))) = v192
				if base.Ui32(v166) < base.Ui32(v191) {
					v176 = v189
					v177 = v191
					continue
				} else {
					break
				}
				break
			}
			v197 = v189
			v198 = v191
		} else {
			v197 = v172
			v198 = v165
		}
		v209 = int32(0)
		if base.Ui32(v171) < base.Ui32(v198) {
			v215 = v197
			v216 = v198
			v217 = v209
			v218 = v170 - int32(4)
			for {
				v227 = int32(4)
				v228 = v215 - v227
				v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4)))
				v231 = v216 - v227
				v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4)))
				v234 = v229 + (v232 + v217)
				v238 = base.B2i32(int32(999999999) < v234)
				if int32(999999999) < v234 {
					v239 = v234 - int32(1000000000)
				} else {
					v239 = v234
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 4))) = v239
				if base.Ui32(v171) < base.Ui32(v231) {
					v215 = v228
					v216 = v231
					v217 = v238
					v218 = v218 - int32(4)
					continue
				} else {
					break
				}
				break
			}
			v246 = v228
			v248 = v238
		} else {
			v246 = v197
			v248 = v209
		}
		v260 = base.B2i32(v114 < v113)
		if v114 < v113 {
			v261 = v113 - v114
		} else {
			v261 = v114 - v113
		}
		v263 = v261 << (uint(int32(2)) % 32)
		if int32(0) < v263 {
			if v114 < v113 {
				v266 = l0
			} else {
				v266 = l1
			}
			v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 16, 4)))
			v271 = v246
			v272 = v267 + v263
			v273 = v248
			for {
				v283 = int32(4)
				v284 = v271 - v283
				v286 = v272 - v283
				v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 4)))
				v288 = v287 + v273
				v292 = base.B2i32(int32(999999999) < v288)
				if int32(999999999) < v288 {
					v293 = v288 - int32(1000000000)
				} else {
					v293 = v288
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4))) = v293
				if base.Ui32(v267) < base.Ui32(v286) {
					v271 = v284
					v272 = v286
					v273 = v292
					continue
				} else {
					break
				}
				break
			}
			v298 = v284
			v300 = v292
		} else {
			v298 = v246
			v300 = v248
		}
		if v300 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298-int32(4))), 0, 4))) = int32(1)
		} else {
		}
		return v84
	}
}
func F_dynstr_append_mem(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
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
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v11 = v10 + l2
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v12) <= base.Ui32(v11) {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893364, 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v17 = v16 + v11
		v18 = base.I32_rem_u_s(v17, v16)
		v19 = v17 - v18
		v21 = F_my_realloc(m, v9, v19, int32(16))
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			if v21 == int32(0) {
				return int32(1)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v19
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v21
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v32 = v31
				v33 = v21
				if l2 != 0 {
					base.MemoryCopy(m, v32+v33, l1, l2)
				} else {
				}
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v40 = v39 + l2
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v40
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v44 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v40)), 0, 1))) = uint8(v44)
				return v44
			}
		}
	} else {
		v32 = v10
		v33 = v9
		if l2 != 0 {
			base.MemoryCopy(m, v32+v33, l1, l2)
		} else {
		}
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v40 = v39 + l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v40
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v44 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v40)), 0, 1))) = uint8(v44)
		return v44
	}
}
func F_dynstr_realloc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	v3 = int32(0)
	if l1 == v3 {
		v31 = v3
		return v31
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v10 = v9 + l1
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if base.Ui32(v10) <= base.Ui32(v11) {
			v31 = v3
			return v31
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v16 = v13 + v10 - int32(1)
			v17 = base.I32_rem_u_s(v16, v13)
			v18 = v16 - v17
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v18
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893364, 0, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v24 = F_my_realloc(m, v22, v18, int32(16))
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v24
				if v24 != 0 {
					v31 = v3
				} else {
					v31 = int32(1)
				}
				return v31
			}
		}
	}
}
