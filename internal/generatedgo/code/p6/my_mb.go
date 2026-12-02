package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_mb_wc_big5(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v43 int32
	_ = v43
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v76 int32
	_ = v76
	if base.Ui32(l3) <= base.Ui32(l2) {
		return int32(-101)
	} else {
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v10 = base.I32_extend8_s(v9)
		if int32(0) <= v10 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v9
			return int32(1)
		} else {
			if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
				return int32(-102)
			} else {
				v21 = int32(0)
				if base.Ui32(int32(88)) < base.Ui32((v10+int32(95))&int32(255)) {
					v76 = v21
					return v76
				} else {
					v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
					if base.Ui32((v28-int32(127))&int32(255)) <= base.Ui32(int32(192)) {
						if base.Ui32((v28+int32(1))&int32(255)) < base.Ui32(int32(162)) {
							v76 = v21
							return v76
						} else {
							v43 = v9<<(uint(int32(8))%32) | v28
							if base.Ui32(v43-int32(41280)) < base.Ui32(int32(9917)) {
								v56 = int32(-82560)
								v57 = int32(13685872)
								v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v43<<(uint(int32(1))%32)+v56)), 0, 2))))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v62
								if v62 == int32(0) {
									v76 = int32(-2)
									return v76
								} else {
									return int32(2)
								}
							} else {
								if base.Ui32(int32(12445)) <= base.Ui32(v43-int32(51520)) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
									v76 = int32(-2)
									return v76
								} else {
									v56 = int32(-103040)
									v57 = int32(13705712)
									v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v43<<(uint(int32(1))%32)+v56)), 0, 2))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v62
									if v62 == int32(0) {
										v76 = int32(-2)
										return v76
									} else {
										return int32(2)
									}
								}
							}
						}
					} else {
						v43 = v9<<(uint(int32(8))%32) | v28
						if base.Ui32(v43-int32(41280)) < base.Ui32(int32(9917)) {
							v56 = int32(-82560)
							v57 = int32(13685872)
							v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v43<<(uint(int32(1))%32)+v56)), 0, 2))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v62
							if v62 == int32(0) {
								v76 = int32(-2)
								return v76
							} else {
								return int32(2)
							}
						} else {
							if base.Ui32(int32(12445)) <= base.Ui32(v43-int32(51520)) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
								v76 = int32(-2)
								return v76
							} else {
								v56 = int32(-103040)
								v57 = int32(13705712)
								v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v43<<(uint(int32(1))%32)+v56)), 0, 2))))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v62
								if v62 == int32(0) {
									v76 = int32(-2)
									return v76
								} else {
									return int32(2)
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_my_mb_wc_euc_jp(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	if base.Ui32(l3) <= base.Ui32(l2) {
		return int32(-101)
	} else {
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v10 = base.I32_extend8_s(v9)
		if int32(0) <= v10 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v9
			return int32(1)
		} else {
			if base.Ui32((v10+int32(95))&int32(255)) <= base.Ui32(int32(93)) {
				v22 = int32(2)
				if base.Ui32(l3) < base.Ui32(l2+v22) {
					return int32(-102)
				} else {
					v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
					v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9<<(uint(int32(9))%32)|v30<<(uint(int32(1))%32))), 14080784, 2))))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v34
					if v34 != 0 {
						v100 = v22
						return v100
					} else {
						v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
						if base.Ui32(int32(162)) <= base.Ui32((v38+int32(1))&int32(255)) {
							v45 = int32(-2)
						} else {
							v45 = int32(0)
						}
						return v45
					}
				}
			} else {
				v47 = int32(0)
				switch v9 - int32(142) {
				case 0:
					if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
						return int32(-102)
					} else {
						v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
						if base.Ui32((v55+int32(32))&int32(255)) < base.Ui32(int32(193)) {
							v100 = v47
							return v100
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v55 + int32(65216)
							return int32(2)
						}
					}
				case 1:
					v67 = int32(3)
					if base.Ui32(l3) < base.Ui32(l2+v67) {
						return int32(-103)
					} else {
						v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
						v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
						v80 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73<<(uint(int32(9))%32)|v76<<(uint(int32(1))%32))), 14211856, 2))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v80
						if v80 != 0 {
							v100 = v67
							return v100
						} else {
							v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
							if base.Ui32((v82+int32(1))&int32(255)) < base.Ui32(int32(162)) {
								return int32(0)
							} else {
								v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
								if base.Ui32(v92) < base.Ui32(int32(161)) {
									v100 = int32(0)
								} else {
									if v92 != int32(255) {
										v99 = int32(-3)
									} else {
										v99 = int32(0)
									}
									v100 = v99
								}
								return v100
							}
						}
					}
				default:
					v100 = v47
					return v100
				}
			}
		}
	}
}
func F_my_mb_wc_filename(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v96 int32
	_ = v96
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	v5 = int32(0)
	if base.Ui32(l3) <= base.Ui32(l2) {
		return int32(-101)
	} else {
		v13 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		if v13 < int32(0) {
			v109 = v5
			return v109
		} else {
			v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 13661712, 1))))
			if v17 != 0 {
				v96 = v13
				v104 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v96
				v109 = v104
				return v109
			} else {
				if v13 != int32(64) {
					v109 = v5
					return v109
				} else {
					v21 = l2 + int32(3)
					if base.Ui32(l3) < base.Ui32(v21) {
						return int32(-103)
					} else {
						v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
						if v25 == int32(0) {
							v109 = v5
							return v109
						} else {
							v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
							v29 = base.I32_extend8_s(v25)
							if v29 < int32(48) {
								if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
									return int32(-105)
								} else {
									v64 = int32(0)
									v65 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 13673840, 1))))
									if v65 < v64 {
										v109 = v64
									} else {
										v68 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 13673840, 1))))
										if v68 < int32(0) {
											v109 = v64
										} else {
											v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
											v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 13673840, 1))))
											if v71 != 0 {
												v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))))
												v76 = v75
											} else {
												v76 = int32(0)
											}
											if base.I32_extend8_s(v72) < int32(0) {
												v109 = v64
											} else {
												v79 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 13673840, 1))))
												if v79 < int32(0) {
													v109 = v64
												} else {
													v82 = int32(255)
													v96 = v68&v82<<(uint(int32(8))%32) + v65&v82<<(uint(int32(12))%32) + v72<<(uint(int32(4))%32) + v79
													v104 = int32(5)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v96
													v109 = v104
												}
											}
										}
									}
									return v109
								}
							} else {
								v32 = base.I32_extend8_s(v28)
								if v32 < int32(48) {
									if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
										return int32(-105)
									} else {
										v64 = int32(0)
										v65 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 13673840, 1))))
										if v65 < v64 {
											v109 = v64
										} else {
											v68 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 13673840, 1))))
											if v68 < int32(0) {
												v109 = v64
											} else {
												v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
												v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 13673840, 1))))
												if v71 != 0 {
													v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))))
													v76 = v75
												} else {
													v76 = int32(0)
												}
												if base.I32_extend8_s(v72) < int32(0) {
													v109 = v64
												} else {
													v79 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 13673840, 1))))
													if v79 < int32(0) {
														v109 = v64
													} else {
														v82 = int32(255)
														v96 = v68&v82<<(uint(int32(8))%32) + v65&v82<<(uint(int32(12))%32) + v72<<(uint(int32(4))%32) + v79
														v104 = int32(5)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v96
														v109 = v104
													}
												}
											}
										}
										return v109
									}
								} else {
									v39 = v25*int32(80) + v28 - int32(3840)
									if base.Ui32(int32(6041)) < base.Ui32(v39) {
										if v29 != int32(64) {
											if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
												return int32(-105)
											} else {
												v64 = int32(0)
												v65 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 13673840, 1))))
												if v65 < v64 {
													v109 = v64
												} else {
													v68 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 13673840, 1))))
													if v68 < int32(0) {
														v109 = v64
													} else {
														v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
														v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 13673840, 1))))
														if v71 != 0 {
															v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))))
															v76 = v75
														} else {
															v76 = int32(0)
														}
														if base.I32_extend8_s(v72) < int32(0) {
															v109 = v64
														} else {
															v79 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 13673840, 1))))
															if v79 < int32(0) {
																v109 = v64
															} else {
																v82 = int32(255)
																v96 = v68&v82<<(uint(int32(8))%32) + v65&v82<<(uint(int32(12))%32) + v72<<(uint(int32(4))%32) + v79
																v104 = int32(5)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v96
																v109 = v104
															}
														}
													}
												}
												return v109
											}
										} else {
											if v32 != int32(64) {
												if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
													return int32(-105)
												} else {
													v64 = int32(0)
													v65 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 13673840, 1))))
													if v65 < v64 {
														v109 = v64
													} else {
														v68 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 13673840, 1))))
														if v68 < int32(0) {
															v109 = v64
														} else {
															v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
															v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 13673840, 1))))
															if v71 != 0 {
																v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))))
																v76 = v75
															} else {
																v76 = int32(0)
															}
															if base.I32_extend8_s(v72) < int32(0) {
																v109 = v64
															} else {
																v79 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 13673840, 1))))
																if v79 < int32(0) {
																	v109 = v64
																} else {
																	v82 = int32(255)
																	v96 = v68&v82<<(uint(int32(8))%32) + v65&v82<<(uint(int32(12))%32) + v72<<(uint(int32(4))%32) + v79
																	v104 = int32(5)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v96
																	v109 = v104
																}
															}
														}
													}
													return v109
												}
											} else {
												v96 = int32(0)
												v104 = int32(3)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v96
												v109 = v104
												return v109
											}
										}
									} else {
										v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39<<(uint(int32(1))%32)+int32(13661744))), 0, 2))))
										if v46 == int32(0) {
											if v29 != int32(64) {
												if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
													return int32(-105)
												} else {
													v64 = int32(0)
													v65 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 13673840, 1))))
													if v65 < v64 {
														v109 = v64
													} else {
														v68 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 13673840, 1))))
														if v68 < int32(0) {
															v109 = v64
														} else {
															v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
															v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 13673840, 1))))
															if v71 != 0 {
																v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))))
																v76 = v75
															} else {
																v76 = int32(0)
															}
															if base.I32_extend8_s(v72) < int32(0) {
																v109 = v64
															} else {
																v79 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 13673840, 1))))
																if v79 < int32(0) {
																	v109 = v64
																} else {
																	v82 = int32(255)
																	v96 = v68&v82<<(uint(int32(8))%32) + v65&v82<<(uint(int32(12))%32) + v72<<(uint(int32(4))%32) + v79
																	v104 = int32(5)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v96
																	v109 = v104
																}
															}
														}
													}
													return v109
												}
											} else {
												if v32 != int32(64) {
													if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
														return int32(-105)
													} else {
														v64 = int32(0)
														v65 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 13673840, 1))))
														if v65 < v64 {
															v109 = v64
														} else {
															v68 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 13673840, 1))))
															if v68 < int32(0) {
																v109 = v64
															} else {
																v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
																v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 13673840, 1))))
																if v71 != 0 {
																	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))))
																	v76 = v75
																} else {
																	v76 = int32(0)
																}
																if base.I32_extend8_s(v72) < int32(0) {
																	v109 = v64
																} else {
																	v79 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 13673840, 1))))
																	if v79 < int32(0) {
																		v109 = v64
																	} else {
																		v82 = int32(255)
																		v96 = v68&v82<<(uint(int32(8))%32) + v65&v82<<(uint(int32(12))%32) + v72<<(uint(int32(4))%32) + v79
																		v104 = int32(5)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v96
																		v109 = v104
																	}
																}
															}
														}
														return v109
													}
												} else {
													v96 = int32(0)
													v104 = int32(3)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v96
													v109 = v104
													return v109
												}
											}
										} else {
											v96 = v46
											v104 = int32(3)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v96
											v109 = v104
											return v109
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
