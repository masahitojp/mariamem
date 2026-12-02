package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_HMAC_Final(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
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
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	v4 = int32(0)
	if l0 == v4 {
		v118 = v4
	} else {
		if l1 == int32(0) {
			v118 = v4
		} else {
			v11 = int32(-173)
			if l0 == int32(0) {
				v96 = v11
			} else {
				if l1 == int32(0) {
					v96 = v11
				} else {
					v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))))
					if v16 == int32(0) {
						v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
						v22 = F_HmacKeyHashUpdate(m, v19, l0, l0+int32(224))
						mBase = m.M
						if v22 != 0 {
							v96 = v22
						} else {
							v23 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v23)
							v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
							switch v27 - int32(3) {
							case 0:
								v31 = l0 + int32(480)
								v32 = F_wc_Md5Final(m, l0, v31)
								mBase = m.M
								if v32 != 0 {
									v96 = v32
								} else {
									v36 = F_wc_Md5Update(m, l0, l0+int32(352), int32(64))
									mBase = m.M
									if v36 != 0 {
										v96 = v36
									} else {
										v38 = F_wc_Md5Update(m, l0, v31, int32(16))
										mBase = m.M
										if v38 != 0 {
											v96 = v38
										} else {
											v39 = F_wc_Md5Final(m, l0, l1)
											mBase = m.M
											v92 = v39
											if v92 != 0 {
												v96 = v92
											} else {
												v93 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v93)
												v96 = v93
											}
										}
									}
								}
							case 1:
								v41 = l0 + int32(480)
								v42 = F_wc_ShaFinal(m, l0, v41)
								mBase = m.M
								if v42 != 0 {
									v96 = v42
								} else {
									v46 = F_wc_ShaUpdate(m, l0, l0+int32(352), int32(64))
									mBase = m.M
									if v46 != 0 {
										v96 = v46
									} else {
										v48 = F_wc_ShaUpdate(m, l0, v41, int32(20))
										mBase = m.M
										if v48 != 0 {
											v96 = v48
										} else {
											v49 = F_wc_ShaFinal(m, l0, l1)
											mBase = m.M
											v92 = v49
											if v92 != 0 {
												v96 = v92
											} else {
												v93 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v93)
												v96 = v93
											}
										}
									}
								}
							case 2:
								v51 = l0 + int32(480)
								v52 = F_wc_Sha224Final(m, l0, v51)
								mBase = m.M
								if v52 != 0 {
									v96 = v52
								} else {
									v56 = F_wc_Sha256Update(m, l0, l0+int32(352), int32(64))
									mBase = m.M
									if v56 != 0 {
										v96 = v56
									} else {
										v58 = F_wc_Sha256Update(m, l0, v51, int32(28))
										mBase = m.M
										if v58 != 0 {
											v96 = v58
										} else {
											v59 = F_wc_Sha224Final(m, l0, l1)
											mBase = m.M
											v92 = v59
											if v92 != 0 {
												v96 = v92
											} else {
												v93 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v93)
												v96 = v93
											}
										}
									}
								}
							case 3:
								v61 = l0 + int32(480)
								v62 = F_wc_Sha256Final(m, l0, v61)
								mBase = m.M
								if v62 != 0 {
									v96 = v62
								} else {
									v66 = F_wc_Sha256Update(m, l0, l0+int32(352), int32(64))
									mBase = m.M
									if v66 != 0 {
										v96 = v66
									} else {
										v68 = F_wc_Sha256Update(m, l0, v61, int32(32))
										mBase = m.M
										if v68 != 0 {
											v96 = v68
										} else {
											v69 = F_wc_Sha256Final(m, l0, l1)
											mBase = m.M
											v92 = v69
											if v92 != 0 {
												v96 = v92
											} else {
												v93 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v93)
												v96 = v93
											}
										}
									}
								}
							case 4:
								v71 = l0 + int32(480)
								v72 = F_wc_Sha384Final(m, l0, v71)
								mBase = m.M
								if v72 != 0 {
									v96 = v72
								} else {
									v76 = F_wc_Sha512Update(m, l0, l0+int32(352), int32(128))
									mBase = m.M
									if v76 != 0 {
										v96 = v76
									} else {
										v78 = F_wc_Sha512Update(m, l0, v71, int32(48))
										mBase = m.M
										if v78 != 0 {
											v96 = v78
										} else {
											v79 = F_wc_Sha384Final(m, l0, l1)
											mBase = m.M
											v92 = v79
											if v92 != 0 {
												v96 = v92
											} else {
												v93 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v93)
												v96 = v93
											}
										}
									}
								}
							case 5:
								v81 = l0 + int32(480)
								v82 = F_wc_Sha512Final(m, l0, v81)
								mBase = m.M
								if v82 != 0 {
									v96 = v82
								} else {
									v86 = F_wc_Sha512Update(m, l0, l0+int32(352), int32(128))
									mBase = m.M
									if v86 != 0 {
										v96 = v86
									} else {
										v88 = F_wc_Sha512Update(m, l0, v81, int32(64))
										mBase = m.M
										if v88 != 0 {
											v96 = v88
										} else {
											v89 = F_wc_Sha512Final(m, l0, l1)
											mBase = m.M
											v92 = v89
											if v92 != 0 {
												v96 = v92
											} else {
												v93 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v93)
												v96 = v93
											}
										}
									}
								}
							default:
								v96 = int32(-173)
							}
						}
					} else {
						v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
						switch v27 - int32(3) {
						case 0:
							v31 = l0 + int32(480)
							v32 = F_wc_Md5Final(m, l0, v31)
							mBase = m.M
							if v32 != 0 {
								v96 = v32
							} else {
								v36 = F_wc_Md5Update(m, l0, l0+int32(352), int32(64))
								mBase = m.M
								if v36 != 0 {
									v96 = v36
								} else {
									v38 = F_wc_Md5Update(m, l0, v31, int32(16))
									mBase = m.M
									if v38 != 0 {
										v96 = v38
									} else {
										v39 = F_wc_Md5Final(m, l0, l1)
										mBase = m.M
										v92 = v39
										if v92 != 0 {
											v96 = v92
										} else {
											v93 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v93)
											v96 = v93
										}
									}
								}
							}
						case 1:
							v41 = l0 + int32(480)
							v42 = F_wc_ShaFinal(m, l0, v41)
							mBase = m.M
							if v42 != 0 {
								v96 = v42
							} else {
								v46 = F_wc_ShaUpdate(m, l0, l0+int32(352), int32(64))
								mBase = m.M
								if v46 != 0 {
									v96 = v46
								} else {
									v48 = F_wc_ShaUpdate(m, l0, v41, int32(20))
									mBase = m.M
									if v48 != 0 {
										v96 = v48
									} else {
										v49 = F_wc_ShaFinal(m, l0, l1)
										mBase = m.M
										v92 = v49
										if v92 != 0 {
											v96 = v92
										} else {
											v93 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v93)
											v96 = v93
										}
									}
								}
							}
						case 2:
							v51 = l0 + int32(480)
							v52 = F_wc_Sha224Final(m, l0, v51)
							mBase = m.M
							if v52 != 0 {
								v96 = v52
							} else {
								v56 = F_wc_Sha256Update(m, l0, l0+int32(352), int32(64))
								mBase = m.M
								if v56 != 0 {
									v96 = v56
								} else {
									v58 = F_wc_Sha256Update(m, l0, v51, int32(28))
									mBase = m.M
									if v58 != 0 {
										v96 = v58
									} else {
										v59 = F_wc_Sha224Final(m, l0, l1)
										mBase = m.M
										v92 = v59
										if v92 != 0 {
											v96 = v92
										} else {
											v93 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v93)
											v96 = v93
										}
									}
								}
							}
						case 3:
							v61 = l0 + int32(480)
							v62 = F_wc_Sha256Final(m, l0, v61)
							mBase = m.M
							if v62 != 0 {
								v96 = v62
							} else {
								v66 = F_wc_Sha256Update(m, l0, l0+int32(352), int32(64))
								mBase = m.M
								if v66 != 0 {
									v96 = v66
								} else {
									v68 = F_wc_Sha256Update(m, l0, v61, int32(32))
									mBase = m.M
									if v68 != 0 {
										v96 = v68
									} else {
										v69 = F_wc_Sha256Final(m, l0, l1)
										mBase = m.M
										v92 = v69
										if v92 != 0 {
											v96 = v92
										} else {
											v93 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v93)
											v96 = v93
										}
									}
								}
							}
						case 4:
							v71 = l0 + int32(480)
							v72 = F_wc_Sha384Final(m, l0, v71)
							mBase = m.M
							if v72 != 0 {
								v96 = v72
							} else {
								v76 = F_wc_Sha512Update(m, l0, l0+int32(352), int32(128))
								mBase = m.M
								if v76 != 0 {
									v96 = v76
								} else {
									v78 = F_wc_Sha512Update(m, l0, v71, int32(48))
									mBase = m.M
									if v78 != 0 {
										v96 = v78
									} else {
										v79 = F_wc_Sha384Final(m, l0, l1)
										mBase = m.M
										v92 = v79
										if v92 != 0 {
											v96 = v92
										} else {
											v93 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v93)
											v96 = v93
										}
									}
								}
							}
						case 5:
							v81 = l0 + int32(480)
							v82 = F_wc_Sha512Final(m, l0, v81)
							mBase = m.M
							if v82 != 0 {
								v96 = v82
							} else {
								v86 = F_wc_Sha512Update(m, l0, l0+int32(352), int32(128))
								mBase = m.M
								if v86 != 0 {
									v96 = v86
								} else {
									v88 = F_wc_Sha512Update(m, l0, v81, int32(64))
									mBase = m.M
									if v88 != 0 {
										v96 = v88
									} else {
										v89 = F_wc_Sha512Final(m, l0, l1)
										mBase = m.M
										v92 = v89
										if v92 != 0 {
											v96 = v92
										} else {
											v93 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v93)
											v96 = v93
										}
									}
								}
							}
						default:
							v96 = int32(-173)
						}
					}
				}
			}
			v98 = int32(0)
			v99 = base.B2i32(v96 == v98)
			if l2 == v98 {
				v118 = v99
			} else {
				if v96 != 0 {
					v118 = v99
				} else {
					v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 1))))
					v107 = (v103 - int32(3)) & int32(255)
					if base.Ui32(v107) <= base.Ui32(int32(5)) {
						v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(15928184))), 0, 1))))
						v113 = v112
					} else {
						v113 = int32(0)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v113
					v118 = int32(1)
				}
			}
		}
	}
	return v118
}
func F_wolfSSL_HMAC_size(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
		v10 = v6 - int32(1)
		if base.Ui32(v10) <= base.Ui32(int32(19)) {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10<<(uint(int32(2))%32)+int32(15988176))), 0, 4)))
			v18 = v17
		} else {
			v18 = int32(-173)
		}
		return v18
	}
}
