package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_wc_mb_big5(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	v2 = l1
	v6 = int32(-101)
	if base.Ui32(l3) <= base.Ui32(l2) {
		v99 = v6
		return v99
	} else {
		if v2 <= int32(127) {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v2)
			return int32(1)
		} else {
			if base.Ui32(v2-int32(162)) < base.Ui32(int32(86)) {
				v78 = int32(13730608)
				v79 = int32(-324)
				v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+(v78+v2<<(uint(int32(1))%32)))), 0, 2))))
				if v84 != 0 {
					v87 = v84
					if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
						v99 = v6
					} else {
						v91 = int32(8)
						v95 = v87<<(uint(v91)%32) | int32(base.Ui32(v87)>>(uint(v91)%32))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v95)
						v99 = int32(2)
					}
					return v99
				} else {
					return int32(0)
				}
			} else {
				if base.Ui32(v2-int32(711)) < base.Ui32(int32(395)) {
					v78 = int32(13730784)
					v79 = int32(-1422)
					v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+(v78+v2<<(uint(int32(1))%32)))), 0, 2))))
					if v84 != 0 {
						v87 = v84
						if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
							v99 = v6
						} else {
							v91 = int32(8)
							v95 = v87<<(uint(v91)%32) | int32(base.Ui32(v87)>>(uint(v91)%32))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v95)
							v99 = int32(2)
						}
						return v99
					} else {
						return int32(0)
					}
				} else {
					if base.Ui32(v2-int32(8211)) < base.Ui32(int32(685)) {
						v78 = int32(13731584)
						v79 = int32(-16422)
						v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+(v78+v2<<(uint(int32(1))%32)))), 0, 2))))
						if v84 != 0 {
							v87 = v84
							if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
								v99 = v6
							} else {
								v91 = int32(8)
								v95 = v87<<(uint(v91)%32) | int32(base.Ui32(v87)>>(uint(v91)%32))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v95)
								v99 = int32(2)
							}
							return v99
						} else {
							return int32(0)
						}
					} else {
						if base.Ui32(v2-int32(9312)) < base.Ui32(int32(483)) {
							v78 = int32(13732960)
							v79 = int32(-18624)
							v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+(v78+v2<<(uint(int32(1))%32)))), 0, 2))))
							if v84 != 0 {
								v87 = v84
								if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
									v99 = v6
								} else {
									v91 = int32(8)
									v95 = v87<<(uint(v91)%32) | int32(base.Ui32(v87)>>(uint(v91)%32))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v95)
									v99 = int32(2)
								}
								return v99
							} else {
								return int32(0)
							}
						} else {
							if base.Ui32(v2-int32(12288)) < base.Ui32(int32(298)) {
								v78 = int32(13733936)
								v79 = int32(-24576)
								v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+(v78+v2<<(uint(int32(1))%32)))), 0, 2))))
								if v84 != 0 {
									v87 = v84
									if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
										v99 = v6
									} else {
										v91 = int32(8)
										v95 = v87<<(uint(v91)%32) | int32(base.Ui32(v87)>>(uint(v91)%32))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v95)
										v99 = int32(2)
									}
									return v99
								} else {
									return int32(0)
								}
							} else {
								if v2 == int32(12963) {
									v87 = int32(41408)
									if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
										v99 = v6
									} else {
										v91 = int32(8)
										v95 = v87<<(uint(v91)%32) | int32(base.Ui32(v87)>>(uint(v91)%32))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v95)
										v99 = int32(2)
									}
									return v99
								} else {
									if base.Ui32(v2-int32(13198)) < base.Ui32(int32(72)) {
										v78 = int32(13734544)
										v79 = int32(-26396)
										v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+(v78+v2<<(uint(int32(1))%32)))), 0, 2))))
										if v84 != 0 {
											v87 = v84
											if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
												v99 = v6
											} else {
												v91 = int32(8)
												v95 = v87<<(uint(v91)%32) | int32(base.Ui32(v87)>>(uint(v91)%32))
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v95)
												v99 = int32(2)
											}
											return v99
										} else {
											return int32(0)
										}
									} else {
										if base.Ui32(v2-int32(19968)) < base.Ui32(int32(18052)) {
											v78 = int32(13734688)
											v79 = int32(-39936)
											v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+(v78+v2<<(uint(int32(1))%32)))), 0, 2))))
											if v84 != 0 {
												v87 = v84
												if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
													v99 = v6
												} else {
													v91 = int32(8)
													v95 = v87<<(uint(v91)%32) | int32(base.Ui32(v87)>>(uint(v91)%32))
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v95)
													v99 = int32(2)
												}
												return v99
											} else {
												return int32(0)
											}
										} else {
											if base.Ui32(v2-int32(38263)) < base.Ui32(int32(2606)) {
												v78 = int32(13770800)
												v79 = int32(-76526)
												v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+(v78+v2<<(uint(int32(1))%32)))), 0, 2))))
												if v84 != 0 {
													v87 = v84
													if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
														v99 = v6
													} else {
														v91 = int32(8)
														v95 = v87<<(uint(v91)%32) | int32(base.Ui32(v87)>>(uint(v91)%32))
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v95)
														v99 = int32(2)
													}
													return v99
												} else {
													return int32(0)
												}
											} else {
												if v2&int32(2147483646) == int32(64012) {
													v78 = int32(13776012)
													v79 = int32(-128024)
													v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+(v78+v2<<(uint(int32(1))%32)))), 0, 2))))
													if v84 != 0 {
														v87 = v84
														if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
															v99 = v6
														} else {
															v91 = int32(8)
															v95 = v87<<(uint(v91)%32) | int32(base.Ui32(v87)>>(uint(v91)%32))
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v95)
															v99 = int32(2)
														}
														return v99
													} else {
														return int32(0)
													}
												} else {
													if base.Ui32(int32(461)) < base.Ui32(v2-int32(65072)) {
														return int32(0)
													} else {
														v78 = int32(13776016)
														v79 = int32(-130144)
														v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+(v78+v2<<(uint(int32(1))%32)))), 0, 2))))
														if v84 != 0 {
															v87 = v84
															if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
																v99 = v6
															} else {
																v91 = int32(8)
																v95 = v87<<(uint(v91)%32) | int32(base.Ui32(v87)>>(uint(v91)%32))
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v95)
																v99 = int32(2)
															}
															return v99
														} else {
															return int32(0)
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
	}
}
func F_my_wc_mb_filename(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v10 int32
	_ = v10
	var v21 int32
	_ = v21
	var v31 int32
	_ = v31
	var v41 int32
	_ = v41
	var v51 int32
	_ = v51
	var v62 int32
	_ = v62
	var v71 int32
	_ = v71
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
	var v84 int32
	_ = v84
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	v2 = l1
	if base.Ui32(l3) <= base.Ui32(l2) {
		return int32(-101)
	} else {
		if base.Ui32(int32(127)) < base.Ui32(v2) {
			if base.Ui32(l3) < base.Ui32(l2+int32(3)) {
				return int32(-103)
			} else {
				v21 = int32(64)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v21)
				if base.Ui32(v2-int32(192)) <= base.Ui32(int32(1343)) {
					v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2<<(uint(int32(1))%32)+int32(13675088))), 0, 2))))
					if v31 != 0 {
						v74 = v31
						v75 = int32(80)
						v76 = base.I32_div_u_s(v74, v75)
						v77 = int32(48)
						v78 = v76 + v77
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v78)
						v84 = v74 - v76*v75 + v77
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v84)
						return int32(3)
					} else {
						if v2&int32(-512) == int32(7680) {
							v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2<<(uint(int32(1))%32)+int32(13658768))), 0, 2))))
							if v41 != 0 {
								v74 = v41
								v75 = int32(80)
								v76 = base.I32_div_u_s(v74, v75)
								v77 = int32(48)
								v78 = v76 + v77
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v78)
								v84 = v74 - v76*v75 + v77
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v84)
								return int32(3)
							} else {
								if v2&int32(-32) == int32(8544) {
									v51 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2<<(uint(int32(1))%32)+int32(13658064))), 0, 2))))
									if v51 == int32(0) {
										if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
											return int32(-105)
										} else {
											v94 = int32(15)
											v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v96)
											v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(4))%32))&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v102)
											v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(8))%32))&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v108)
											v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(12))%32))&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v114)
											return int32(5)
										}
									} else {
										v74 = v51
										v75 = int32(80)
										v76 = base.I32_div_u_s(v74, v75)
										v77 = int32(48)
										v78 = v76 + v77
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v78)
										v84 = v74 - v76*v75 + v77
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v84)
										return int32(3)
									}
								} else {
									if base.Ui32(v2-int32(9392)) <= base.Ui32(int32(63)) {
										v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2<<(uint(int32(1))%32)+int32(13656432))), 0, 2))))
										if v62 != 0 {
											v74 = v62
											v75 = int32(80)
											v76 = base.I32_div_u_s(v74, v75)
											v77 = int32(48)
											v78 = v76 + v77
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v78)
											v84 = v74 - v76*v75 + v77
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v84)
											return int32(3)
										} else {
											if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
												return int32(-105)
											} else {
												v94 = int32(15)
												v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v96)
												v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(4))%32))&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v102)
												v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(8))%32))&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v108)
												v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(12))%32))&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v114)
												return int32(5)
											}
										}
									} else {
										if base.Ui32(int32(63)) < base.Ui32(v2-int32(65312)) {
											if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
												return int32(-105)
											} else {
												v94 = int32(15)
												v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v96)
												v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(4))%32))&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v102)
												v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(8))%32))&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v108)
												v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(12))%32))&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v114)
												return int32(5)
											}
										} else {
											v71 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2<<(uint(int32(1))%32)+int32(13544720))), 0, 2))))
											if v71 == int32(0) {
												if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
													return int32(-105)
												} else {
													v94 = int32(15)
													v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2&v94)), 13674096, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v96)
													v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(4))%32))&v94)), 13674096, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v102)
													v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(8))%32))&v94)), 13674096, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v108)
													v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(12))%32))&v94)), 13674096, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v114)
													return int32(5)
												}
											} else {
												v74 = v71
												v75 = int32(80)
												v76 = base.I32_div_u_s(v74, v75)
												v77 = int32(48)
												v78 = v76 + v77
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v78)
												v84 = v74 - v76*v75 + v77
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v84)
												return int32(3)
											}
										}
									}
								}
							}
						} else {
							if v2&int32(-32) == int32(8544) {
								v51 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2<<(uint(int32(1))%32)+int32(13658064))), 0, 2))))
								if v51 == int32(0) {
									if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
										return int32(-105)
									} else {
										v94 = int32(15)
										v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2&v94)), 13674096, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v96)
										v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(4))%32))&v94)), 13674096, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v102)
										v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(8))%32))&v94)), 13674096, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v108)
										v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(12))%32))&v94)), 13674096, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v114)
										return int32(5)
									}
								} else {
									v74 = v51
									v75 = int32(80)
									v76 = base.I32_div_u_s(v74, v75)
									v77 = int32(48)
									v78 = v76 + v77
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v78)
									v84 = v74 - v76*v75 + v77
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v84)
									return int32(3)
								}
							} else {
								if base.Ui32(v2-int32(9392)) <= base.Ui32(int32(63)) {
									v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2<<(uint(int32(1))%32)+int32(13656432))), 0, 2))))
									if v62 != 0 {
										v74 = v62
										v75 = int32(80)
										v76 = base.I32_div_u_s(v74, v75)
										v77 = int32(48)
										v78 = v76 + v77
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v78)
										v84 = v74 - v76*v75 + v77
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v84)
										return int32(3)
									} else {
										if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
											return int32(-105)
										} else {
											v94 = int32(15)
											v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v96)
											v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(4))%32))&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v102)
											v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(8))%32))&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v108)
											v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(12))%32))&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v114)
											return int32(5)
										}
									}
								} else {
									if base.Ui32(int32(63)) < base.Ui32(v2-int32(65312)) {
										if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
											return int32(-105)
										} else {
											v94 = int32(15)
											v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v96)
											v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(4))%32))&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v102)
											v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(8))%32))&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v108)
											v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(12))%32))&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v114)
											return int32(5)
										}
									} else {
										v71 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2<<(uint(int32(1))%32)+int32(13544720))), 0, 2))))
										if v71 == int32(0) {
											if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
												return int32(-105)
											} else {
												v94 = int32(15)
												v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v96)
												v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(4))%32))&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v102)
												v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(8))%32))&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v108)
												v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(12))%32))&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v114)
												return int32(5)
											}
										} else {
											v74 = v71
											v75 = int32(80)
											v76 = base.I32_div_u_s(v74, v75)
											v77 = int32(48)
											v78 = v76 + v77
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v78)
											v84 = v74 - v76*v75 + v77
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v84)
											return int32(3)
										}
									}
								}
							}
						}
					}
				} else {
					if v2&int32(-512) == int32(7680) {
						v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2<<(uint(int32(1))%32)+int32(13658768))), 0, 2))))
						if v41 != 0 {
							v74 = v41
							v75 = int32(80)
							v76 = base.I32_div_u_s(v74, v75)
							v77 = int32(48)
							v78 = v76 + v77
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v78)
							v84 = v74 - v76*v75 + v77
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v84)
							return int32(3)
						} else {
							if v2&int32(-32) == int32(8544) {
								v51 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2<<(uint(int32(1))%32)+int32(13658064))), 0, 2))))
								if v51 == int32(0) {
									if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
										return int32(-105)
									} else {
										v94 = int32(15)
										v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2&v94)), 13674096, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v96)
										v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(4))%32))&v94)), 13674096, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v102)
										v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(8))%32))&v94)), 13674096, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v108)
										v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(12))%32))&v94)), 13674096, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v114)
										return int32(5)
									}
								} else {
									v74 = v51
									v75 = int32(80)
									v76 = base.I32_div_u_s(v74, v75)
									v77 = int32(48)
									v78 = v76 + v77
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v78)
									v84 = v74 - v76*v75 + v77
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v84)
									return int32(3)
								}
							} else {
								if base.Ui32(v2-int32(9392)) <= base.Ui32(int32(63)) {
									v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2<<(uint(int32(1))%32)+int32(13656432))), 0, 2))))
									if v62 != 0 {
										v74 = v62
										v75 = int32(80)
										v76 = base.I32_div_u_s(v74, v75)
										v77 = int32(48)
										v78 = v76 + v77
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v78)
										v84 = v74 - v76*v75 + v77
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v84)
										return int32(3)
									} else {
										if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
											return int32(-105)
										} else {
											v94 = int32(15)
											v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v96)
											v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(4))%32))&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v102)
											v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(8))%32))&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v108)
											v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(12))%32))&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v114)
											return int32(5)
										}
									}
								} else {
									if base.Ui32(int32(63)) < base.Ui32(v2-int32(65312)) {
										if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
											return int32(-105)
										} else {
											v94 = int32(15)
											v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v96)
											v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(4))%32))&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v102)
											v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(8))%32))&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v108)
											v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(12))%32))&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v114)
											return int32(5)
										}
									} else {
										v71 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2<<(uint(int32(1))%32)+int32(13544720))), 0, 2))))
										if v71 == int32(0) {
											if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
												return int32(-105)
											} else {
												v94 = int32(15)
												v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v96)
												v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(4))%32))&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v102)
												v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(8))%32))&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v108)
												v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(12))%32))&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v114)
												return int32(5)
											}
										} else {
											v74 = v71
											v75 = int32(80)
											v76 = base.I32_div_u_s(v74, v75)
											v77 = int32(48)
											v78 = v76 + v77
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v78)
											v84 = v74 - v76*v75 + v77
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v84)
											return int32(3)
										}
									}
								}
							}
						}
					} else {
						if v2&int32(-32) == int32(8544) {
							v51 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2<<(uint(int32(1))%32)+int32(13658064))), 0, 2))))
							if v51 == int32(0) {
								if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
									return int32(-105)
								} else {
									v94 = int32(15)
									v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2&v94)), 13674096, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v96)
									v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(4))%32))&v94)), 13674096, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v102)
									v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(8))%32))&v94)), 13674096, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v108)
									v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(12))%32))&v94)), 13674096, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v114)
									return int32(5)
								}
							} else {
								v74 = v51
								v75 = int32(80)
								v76 = base.I32_div_u_s(v74, v75)
								v77 = int32(48)
								v78 = v76 + v77
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v78)
								v84 = v74 - v76*v75 + v77
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v84)
								return int32(3)
							}
						} else {
							if base.Ui32(v2-int32(9392)) <= base.Ui32(int32(63)) {
								v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2<<(uint(int32(1))%32)+int32(13656432))), 0, 2))))
								if v62 != 0 {
									v74 = v62
									v75 = int32(80)
									v76 = base.I32_div_u_s(v74, v75)
									v77 = int32(48)
									v78 = v76 + v77
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v78)
									v84 = v74 - v76*v75 + v77
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v84)
									return int32(3)
								} else {
									if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
										return int32(-105)
									} else {
										v94 = int32(15)
										v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2&v94)), 13674096, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v96)
										v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(4))%32))&v94)), 13674096, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v102)
										v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(8))%32))&v94)), 13674096, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v108)
										v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(12))%32))&v94)), 13674096, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v114)
										return int32(5)
									}
								}
							} else {
								if base.Ui32(int32(63)) < base.Ui32(v2-int32(65312)) {
									if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
										return int32(-105)
									} else {
										v94 = int32(15)
										v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2&v94)), 13674096, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v96)
										v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(4))%32))&v94)), 13674096, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v102)
										v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(8))%32))&v94)), 13674096, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v108)
										v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(12))%32))&v94)), 13674096, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v114)
										return int32(5)
									}
								} else {
									v71 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2<<(uint(int32(1))%32)+int32(13544720))), 0, 2))))
									if v71 == int32(0) {
										if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
											return int32(-105)
										} else {
											v94 = int32(15)
											v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v96)
											v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(4))%32))&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v102)
											v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(8))%32))&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v108)
											v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(12))%32))&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v114)
											return int32(5)
										}
									} else {
										v74 = v71
										v75 = int32(80)
										v76 = base.I32_div_u_s(v74, v75)
										v77 = int32(48)
										v78 = v76 + v77
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v78)
										v84 = v74 - v76*v75 + v77
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v84)
										return int32(3)
									}
								}
							}
						}
					}
				}
			}
		} else {
			v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 13661712, 1))))
			if v10 == int32(0) {
				if base.Ui32(l3) < base.Ui32(l2+int32(3)) {
					return int32(-103)
				} else {
					v21 = int32(64)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v21)
					if base.Ui32(v2-int32(192)) <= base.Ui32(int32(1343)) {
						v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2<<(uint(int32(1))%32)+int32(13675088))), 0, 2))))
						if v31 != 0 {
							v74 = v31
							v75 = int32(80)
							v76 = base.I32_div_u_s(v74, v75)
							v77 = int32(48)
							v78 = v76 + v77
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v78)
							v84 = v74 - v76*v75 + v77
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v84)
							return int32(3)
						} else {
							if v2&int32(-512) == int32(7680) {
								v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2<<(uint(int32(1))%32)+int32(13658768))), 0, 2))))
								if v41 != 0 {
									v74 = v41
									v75 = int32(80)
									v76 = base.I32_div_u_s(v74, v75)
									v77 = int32(48)
									v78 = v76 + v77
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v78)
									v84 = v74 - v76*v75 + v77
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v84)
									return int32(3)
								} else {
									if v2&int32(-32) == int32(8544) {
										v51 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2<<(uint(int32(1))%32)+int32(13658064))), 0, 2))))
										if v51 == int32(0) {
											if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
												return int32(-105)
											} else {
												v94 = int32(15)
												v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v96)
												v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(4))%32))&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v102)
												v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(8))%32))&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v108)
												v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(12))%32))&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v114)
												return int32(5)
											}
										} else {
											v74 = v51
											v75 = int32(80)
											v76 = base.I32_div_u_s(v74, v75)
											v77 = int32(48)
											v78 = v76 + v77
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v78)
											v84 = v74 - v76*v75 + v77
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v84)
											return int32(3)
										}
									} else {
										if base.Ui32(v2-int32(9392)) <= base.Ui32(int32(63)) {
											v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2<<(uint(int32(1))%32)+int32(13656432))), 0, 2))))
											if v62 != 0 {
												v74 = v62
												v75 = int32(80)
												v76 = base.I32_div_u_s(v74, v75)
												v77 = int32(48)
												v78 = v76 + v77
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v78)
												v84 = v74 - v76*v75 + v77
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v84)
												return int32(3)
											} else {
												if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
													return int32(-105)
												} else {
													v94 = int32(15)
													v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2&v94)), 13674096, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v96)
													v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(4))%32))&v94)), 13674096, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v102)
													v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(8))%32))&v94)), 13674096, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v108)
													v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(12))%32))&v94)), 13674096, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v114)
													return int32(5)
												}
											}
										} else {
											if base.Ui32(int32(63)) < base.Ui32(v2-int32(65312)) {
												if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
													return int32(-105)
												} else {
													v94 = int32(15)
													v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2&v94)), 13674096, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v96)
													v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(4))%32))&v94)), 13674096, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v102)
													v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(8))%32))&v94)), 13674096, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v108)
													v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(12))%32))&v94)), 13674096, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v114)
													return int32(5)
												}
											} else {
												v71 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2<<(uint(int32(1))%32)+int32(13544720))), 0, 2))))
												if v71 == int32(0) {
													if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
														return int32(-105)
													} else {
														v94 = int32(15)
														v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2&v94)), 13674096, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v96)
														v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(4))%32))&v94)), 13674096, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v102)
														v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(8))%32))&v94)), 13674096, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v108)
														v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(12))%32))&v94)), 13674096, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v114)
														return int32(5)
													}
												} else {
													v74 = v71
													v75 = int32(80)
													v76 = base.I32_div_u_s(v74, v75)
													v77 = int32(48)
													v78 = v76 + v77
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v78)
													v84 = v74 - v76*v75 + v77
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v84)
													return int32(3)
												}
											}
										}
									}
								}
							} else {
								if v2&int32(-32) == int32(8544) {
									v51 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2<<(uint(int32(1))%32)+int32(13658064))), 0, 2))))
									if v51 == int32(0) {
										if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
											return int32(-105)
										} else {
											v94 = int32(15)
											v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v96)
											v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(4))%32))&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v102)
											v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(8))%32))&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v108)
											v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(12))%32))&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v114)
											return int32(5)
										}
									} else {
										v74 = v51
										v75 = int32(80)
										v76 = base.I32_div_u_s(v74, v75)
										v77 = int32(48)
										v78 = v76 + v77
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v78)
										v84 = v74 - v76*v75 + v77
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v84)
										return int32(3)
									}
								} else {
									if base.Ui32(v2-int32(9392)) <= base.Ui32(int32(63)) {
										v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2<<(uint(int32(1))%32)+int32(13656432))), 0, 2))))
										if v62 != 0 {
											v74 = v62
											v75 = int32(80)
											v76 = base.I32_div_u_s(v74, v75)
											v77 = int32(48)
											v78 = v76 + v77
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v78)
											v84 = v74 - v76*v75 + v77
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v84)
											return int32(3)
										} else {
											if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
												return int32(-105)
											} else {
												v94 = int32(15)
												v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v96)
												v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(4))%32))&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v102)
												v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(8))%32))&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v108)
												v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(12))%32))&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v114)
												return int32(5)
											}
										}
									} else {
										if base.Ui32(int32(63)) < base.Ui32(v2-int32(65312)) {
											if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
												return int32(-105)
											} else {
												v94 = int32(15)
												v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v96)
												v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(4))%32))&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v102)
												v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(8))%32))&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v108)
												v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(12))%32))&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v114)
												return int32(5)
											}
										} else {
											v71 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2<<(uint(int32(1))%32)+int32(13544720))), 0, 2))))
											if v71 == int32(0) {
												if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
													return int32(-105)
												} else {
													v94 = int32(15)
													v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2&v94)), 13674096, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v96)
													v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(4))%32))&v94)), 13674096, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v102)
													v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(8))%32))&v94)), 13674096, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v108)
													v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(12))%32))&v94)), 13674096, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v114)
													return int32(5)
												}
											} else {
												v74 = v71
												v75 = int32(80)
												v76 = base.I32_div_u_s(v74, v75)
												v77 = int32(48)
												v78 = v76 + v77
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v78)
												v84 = v74 - v76*v75 + v77
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v84)
												return int32(3)
											}
										}
									}
								}
							}
						}
					} else {
						if v2&int32(-512) == int32(7680) {
							v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2<<(uint(int32(1))%32)+int32(13658768))), 0, 2))))
							if v41 != 0 {
								v74 = v41
								v75 = int32(80)
								v76 = base.I32_div_u_s(v74, v75)
								v77 = int32(48)
								v78 = v76 + v77
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v78)
								v84 = v74 - v76*v75 + v77
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v84)
								return int32(3)
							} else {
								if v2&int32(-32) == int32(8544) {
									v51 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2<<(uint(int32(1))%32)+int32(13658064))), 0, 2))))
									if v51 == int32(0) {
										if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
											return int32(-105)
										} else {
											v94 = int32(15)
											v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v96)
											v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(4))%32))&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v102)
											v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(8))%32))&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v108)
											v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(12))%32))&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v114)
											return int32(5)
										}
									} else {
										v74 = v51
										v75 = int32(80)
										v76 = base.I32_div_u_s(v74, v75)
										v77 = int32(48)
										v78 = v76 + v77
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v78)
										v84 = v74 - v76*v75 + v77
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v84)
										return int32(3)
									}
								} else {
									if base.Ui32(v2-int32(9392)) <= base.Ui32(int32(63)) {
										v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2<<(uint(int32(1))%32)+int32(13656432))), 0, 2))))
										if v62 != 0 {
											v74 = v62
											v75 = int32(80)
											v76 = base.I32_div_u_s(v74, v75)
											v77 = int32(48)
											v78 = v76 + v77
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v78)
											v84 = v74 - v76*v75 + v77
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v84)
											return int32(3)
										} else {
											if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
												return int32(-105)
											} else {
												v94 = int32(15)
												v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v96)
												v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(4))%32))&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v102)
												v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(8))%32))&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v108)
												v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(12))%32))&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v114)
												return int32(5)
											}
										}
									} else {
										if base.Ui32(int32(63)) < base.Ui32(v2-int32(65312)) {
											if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
												return int32(-105)
											} else {
												v94 = int32(15)
												v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v96)
												v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(4))%32))&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v102)
												v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(8))%32))&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v108)
												v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(12))%32))&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v114)
												return int32(5)
											}
										} else {
											v71 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2<<(uint(int32(1))%32)+int32(13544720))), 0, 2))))
											if v71 == int32(0) {
												if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
													return int32(-105)
												} else {
													v94 = int32(15)
													v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2&v94)), 13674096, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v96)
													v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(4))%32))&v94)), 13674096, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v102)
													v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(8))%32))&v94)), 13674096, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v108)
													v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(12))%32))&v94)), 13674096, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v114)
													return int32(5)
												}
											} else {
												v74 = v71
												v75 = int32(80)
												v76 = base.I32_div_u_s(v74, v75)
												v77 = int32(48)
												v78 = v76 + v77
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v78)
												v84 = v74 - v76*v75 + v77
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v84)
												return int32(3)
											}
										}
									}
								}
							}
						} else {
							if v2&int32(-32) == int32(8544) {
								v51 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2<<(uint(int32(1))%32)+int32(13658064))), 0, 2))))
								if v51 == int32(0) {
									if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
										return int32(-105)
									} else {
										v94 = int32(15)
										v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2&v94)), 13674096, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v96)
										v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(4))%32))&v94)), 13674096, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v102)
										v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(8))%32))&v94)), 13674096, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v108)
										v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(12))%32))&v94)), 13674096, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v114)
										return int32(5)
									}
								} else {
									v74 = v51
									v75 = int32(80)
									v76 = base.I32_div_u_s(v74, v75)
									v77 = int32(48)
									v78 = v76 + v77
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v78)
									v84 = v74 - v76*v75 + v77
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v84)
									return int32(3)
								}
							} else {
								if base.Ui32(v2-int32(9392)) <= base.Ui32(int32(63)) {
									v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2<<(uint(int32(1))%32)+int32(13656432))), 0, 2))))
									if v62 != 0 {
										v74 = v62
										v75 = int32(80)
										v76 = base.I32_div_u_s(v74, v75)
										v77 = int32(48)
										v78 = v76 + v77
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v78)
										v84 = v74 - v76*v75 + v77
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v84)
										return int32(3)
									} else {
										if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
											return int32(-105)
										} else {
											v94 = int32(15)
											v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v96)
											v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(4))%32))&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v102)
											v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(8))%32))&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v108)
											v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(12))%32))&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v114)
											return int32(5)
										}
									}
								} else {
									if base.Ui32(int32(63)) < base.Ui32(v2-int32(65312)) {
										if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
											return int32(-105)
										} else {
											v94 = int32(15)
											v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v96)
											v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(4))%32))&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v102)
											v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(8))%32))&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v108)
											v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(12))%32))&v94)), 13674096, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v114)
											return int32(5)
										}
									} else {
										v71 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2<<(uint(int32(1))%32)+int32(13544720))), 0, 2))))
										if v71 == int32(0) {
											if base.Ui32(l3) < base.Ui32(l2+int32(5)) {
												return int32(-105)
											} else {
												v94 = int32(15)
												v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v96)
												v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(4))%32))&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v102)
												v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(8))%32))&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v108)
												v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2)>>(uint(int32(12))%32))&v94)), 13674096, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v114)
												return int32(5)
											}
										} else {
											v74 = v71
											v75 = int32(80)
											v76 = base.I32_div_u_s(v74, v75)
											v77 = int32(48)
											v78 = v76 + v77
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v78)
											v84 = v74 - v76*v75 + v77
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v84)
											return int32(3)
										}
									}
								}
							}
						}
					}
				}
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v2)
				return int32(1)
			}
		}
	}
}
func F_my_wc_mb_utf8mb4_bmp_only(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	if base.Ui32(l2) < base.Ui32(l3) {
		if base.Ui32(int32(65535)) < base.Ui32(l1) {
			v13 = int32(65533)
		} else {
			v13 = l1
		}
		if base.Ui32(v13) < base.Ui32(int32(2048)) {
			v16 = int32(2)
		} else {
			v16 = int32(3)
		}
		if base.Ui32(v13) < base.Ui32(int32(128)) {
			v19 = int32(1)
		} else {
			v19 = v16
		}
		if base.Ui32(l3) < base.Ui32(l2+v19) {
			return int32(-100) - v19
		} else {
			switch v19 - int32(2) {
			case 0:
				v36 = v13
				v40 = v36&int32(63) | int32(128)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v40)
				v46 = int32(base.Ui32(v36)>>(uint(int32(6))%32)) | int32(192)
			case 1:
				v30 = v13&int32(63) | int32(128)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v30)
				v36 = int32(base.Ui32(v13)>>(uint(int32(6))%32)) | int32(2048)
				v40 = v36&int32(63) | int32(128)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v40)
				v46 = int32(base.Ui32(v36)>>(uint(int32(6))%32)) | int32(192)
			default:
				v46 = v13
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v46)
			v48 = v19
			return v48
		}
	} else {
		v48 = int32(-101)
		return v48
	}
}
