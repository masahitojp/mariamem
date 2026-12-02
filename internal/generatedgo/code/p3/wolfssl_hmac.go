package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_HMAC_CTX_Init(m *base.Module, l0 int32) int32 {
	if l0 != 0 {
		base.MemoryFill(m, l0, int32(0), int32(816))
	} else {
	}
	return int32(1)
}
func F_wolfSSL_HMAC_Init(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v184 int32
	_ = v184
	v5 = int32(0)
	v8 = base.B2i32(l0 != v5)
	if l0 == v5 {
		v14 = v8
	} else {
		if l3 != 0 {
			v14 = v8
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
			v14 = base.B2i32(v11 != int32(0))
		}
	}
	if l1 != 0 {
		if v14 != 0 {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
			if l3 == int32(0) {
				v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
				if v69 != 0 {
					if l0 != 0 {
						v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
						switch v70 - int32(5) {
						case 0:
							F_wc_Sha224Free(m, l0)
							mBase = m.M
						case 1:
							F_wc_Sha224Free(m, l0)
							mBase = m.M
						case 2:
							F_wc_Sha512Free(m, l0)
							mBase = m.M
						case 3:
							F_wc_Sha512Free(m, l0)
							mBase = m.M
						default:
						}
						v77 = base.AtomicFence(m)
						base.MemoryFill(m, l0, int32(0), int32(552))
						v81 = base.AtomicFence(m)
					} else {
					}
				} else {
				}
				v82 = int32(0)
				if l0 == v82 {
					v93 = int32(-173)
				} else {
					v88 = int32(0)
					base.MemoryFill(m, l0, v88, int32(552))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v82
					v93 = v88
				}
				if l1 == int32(0) {
					if v93 == int32(0) {
						v137 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v137)
						v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v139)
						v145 = int32(128)
						base.MemoryCopy(m, l0+int32(224), l0+int32(556), v145)
						base.MemoryCopy(m, l0+int32(352), l0+int32(684), v145)
						switch v139&int32(255) - int32(3) {
						case 0:
							v160 = F_wc_InitMd5_ex(m, l0, v22, int32(-2))
							mBase = m.M
							v171 = v160
							if v171 != 0 {
								v174 = v171
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
								v174 = int32(0)
							}
						case 1:
							v162 = F_wc_InitSha_ex(m, l0, v22, int32(-2))
							mBase = m.M
							v171 = v162
							if v171 != 0 {
								v174 = v171
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
								v174 = int32(0)
							}
						case 2:
							v164 = F_wc_InitSha224_ex(m, l0, v22, int32(-2))
							mBase = m.M
							v171 = v164
							if v171 != 0 {
								v174 = v171
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
								v174 = int32(0)
							}
						case 3:
							v166 = F_wc_InitSha256_ex(m, l0, v22, int32(-2))
							mBase = m.M
							v171 = v166
							if v171 != 0 {
								v174 = v171
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
								v174 = int32(0)
							}
						case 4:
							v168 = F_wc_InitSha384_ex(m, l0, v22, int32(-2))
							mBase = m.M
							v171 = v168
							if v171 != 0 {
								v174 = v171
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
								v174 = int32(0)
							}
						case 5:
							v170 = F_wc_InitSha512_ex(m, l0, v22, int32(-2))
							mBase = m.M
							v171 = v170
							if v171 != 0 {
								v174 = v171
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
								v174 = int32(0)
							}
						default:
							v174 = int32(-173)
						}
						if v174 == int32(0) {
							return int32(1)
						} else {
							F_WOLFSSL_ERROR_LINE(m, v174, int32(8449731), int32(1879), int32(8706523), int32(0))
							mBase = m.M
							v184 = m.ExcPending
							if v184 != 0 {
								return int32(0)
							} else {
								return v82
							}
						}
					} else {
						return v82
					}
				} else {
					if v93 != 0 {
						if v93 == int32(0) {
							v137 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v137)
							v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v139)
							v145 = int32(128)
							base.MemoryCopy(m, l0+int32(224), l0+int32(556), v145)
							base.MemoryCopy(m, l0+int32(352), l0+int32(684), v145)
							switch v139&int32(255) - int32(3) {
							case 0:
								v160 = F_wc_InitMd5_ex(m, l0, v22, int32(-2))
								mBase = m.M
								v171 = v160
								if v171 != 0 {
									v174 = v171
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
									v174 = int32(0)
								}
							case 1:
								v162 = F_wc_InitSha_ex(m, l0, v22, int32(-2))
								mBase = m.M
								v171 = v162
								if v171 != 0 {
									v174 = v171
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
									v174 = int32(0)
								}
							case 2:
								v164 = F_wc_InitSha224_ex(m, l0, v22, int32(-2))
								mBase = m.M
								v171 = v164
								if v171 != 0 {
									v174 = v171
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
									v174 = int32(0)
								}
							case 3:
								v166 = F_wc_InitSha256_ex(m, l0, v22, int32(-2))
								mBase = m.M
								v171 = v166
								if v171 != 0 {
									v174 = v171
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
									v174 = int32(0)
								}
							case 4:
								v168 = F_wc_InitSha384_ex(m, l0, v22, int32(-2))
								mBase = m.M
								v171 = v168
								if v171 != 0 {
									v174 = v171
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
									v174 = int32(0)
								}
							case 5:
								v170 = F_wc_InitSha512_ex(m, l0, v22, int32(-2))
								mBase = m.M
								v171 = v170
								if v171 != 0 {
									v174 = v171
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
									v174 = int32(0)
								}
							default:
								v174 = int32(-173)
							}
							if v174 == int32(0) {
								return int32(1)
							} else {
								F_WOLFSSL_ERROR_LINE(m, v174, int32(8449731), int32(1879), int32(8706523), int32(0))
								mBase = m.M
								v184 = m.ExcPending
								if v184 != 0 {
									return int32(0)
								} else {
									return v82
								}
							}
						} else {
							return v82
						}
					} else {
						v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
						v98 = F_wc_HmacSetKey_ex(m, l0, v96, l1, l2, int32(1))
						mBase = m.M
						if v98 != 0 {
							F_WOLFSSL_ERROR_LINE(m, v98, int32(8449731), int32(1843), int32(8706523), int32(0))
							mBase = m.M
							v106 = m.ExcPending
							if v106 != 0 {
								return int32(0)
							} else {
								if l0 != 0 {
									v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
									switch v107 - int32(5) {
									case 0:
										F_wc_Sha224Free(m, l0)
										mBase = m.M
									case 1:
										F_wc_Sha224Free(m, l0)
										mBase = m.M
									case 2:
										F_wc_Sha512Free(m, l0)
										mBase = m.M
									case 3:
										F_wc_Sha512Free(m, l0)
										mBase = m.M
									default:
									}
									v114 = base.AtomicFence(m)
									base.MemoryFill(m, l0, int32(0), int32(552))
									v118 = base.AtomicFence(m)
								} else {
								}
								return int32(0)
							}
						} else {
							v125 = int32(128)
							base.MemoryCopy(m, l0+int32(556), l0+int32(224), v125)
							base.MemoryCopy(m, l0+int32(684), l0+int32(352), v125)
							return int32(1)
						}
					}
				}
			} else {
				v29 = F_strcmp(m, l3, int32(8810609))
				mBase = m.M
				if v29 == int32(0) {
					v61 = int32(6)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(552))), 0, 4))) = v61
					v64 = int32(0)
				} else {
					v33 = int32(4)
					v35 = F_strcmp(m, l3, int32(8799805))
					mBase = m.M
					if v35 == int32(0) {
						v61 = v33
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(552))), 0, 4))) = v61
						v64 = int32(0)
					} else {
						v39 = F_strcmp(m, l3, int32(8817347))
						mBase = m.M
						if v39 == int32(0) {
							v61 = v33
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(552))), 0, 4))) = v61
							v64 = int32(0)
						} else {
							v43 = F_strcmp(m, l3, int32(8813221))
							mBase = m.M
							if v43 == int32(0) {
								v61 = int32(5)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(552))), 0, 4))) = v61
								v64 = int32(0)
							} else {
								v48 = F_strcmp(m, l3, int32(8812810))
								mBase = m.M
								if v48 == int32(0) {
									v61 = int32(7)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(552))), 0, 4))) = v61
									v64 = int32(0)
								} else {
									v53 = F_strcmp(m, l3, int32(8816124))
									mBase = m.M
									if v53 == int32(0) {
										v61 = int32(8)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(552))), 0, 4))) = v61
										v64 = int32(0)
									} else {
										v59 = F_strcmp(m, l3, int32(8811604))
										mBase = m.M
										if v59 != 0 {
											v64 = int32(-173)
										} else {
											v61 = int32(3)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(552))), 0, 4))) = v61
											v64 = int32(0)
										}
									}
								}
							}
						}
					}
				}
				if v64 == int32(0) {
					v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
					if v69 != 0 {
						if l0 != 0 {
							v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
							switch v70 - int32(5) {
							case 0:
								F_wc_Sha224Free(m, l0)
								mBase = m.M
							case 1:
								F_wc_Sha224Free(m, l0)
								mBase = m.M
							case 2:
								F_wc_Sha512Free(m, l0)
								mBase = m.M
							case 3:
								F_wc_Sha512Free(m, l0)
								mBase = m.M
							default:
							}
							v77 = base.AtomicFence(m)
							base.MemoryFill(m, l0, int32(0), int32(552))
							v81 = base.AtomicFence(m)
						} else {
						}
					} else {
					}
					v82 = int32(0)
					if l0 == v82 {
						v93 = int32(-173)
					} else {
						v88 = int32(0)
						base.MemoryFill(m, l0, v88, int32(552))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v82
						v93 = v88
					}
					if l1 == int32(0) {
						if v93 == int32(0) {
							v137 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v137)
							v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v139)
							v145 = int32(128)
							base.MemoryCopy(m, l0+int32(224), l0+int32(556), v145)
							base.MemoryCopy(m, l0+int32(352), l0+int32(684), v145)
							switch v139&int32(255) - int32(3) {
							case 0:
								v160 = F_wc_InitMd5_ex(m, l0, v22, int32(-2))
								mBase = m.M
								v171 = v160
								if v171 != 0 {
									v174 = v171
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
									v174 = int32(0)
								}
							case 1:
								v162 = F_wc_InitSha_ex(m, l0, v22, int32(-2))
								mBase = m.M
								v171 = v162
								if v171 != 0 {
									v174 = v171
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
									v174 = int32(0)
								}
							case 2:
								v164 = F_wc_InitSha224_ex(m, l0, v22, int32(-2))
								mBase = m.M
								v171 = v164
								if v171 != 0 {
									v174 = v171
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
									v174 = int32(0)
								}
							case 3:
								v166 = F_wc_InitSha256_ex(m, l0, v22, int32(-2))
								mBase = m.M
								v171 = v166
								if v171 != 0 {
									v174 = v171
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
									v174 = int32(0)
								}
							case 4:
								v168 = F_wc_InitSha384_ex(m, l0, v22, int32(-2))
								mBase = m.M
								v171 = v168
								if v171 != 0 {
									v174 = v171
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
									v174 = int32(0)
								}
							case 5:
								v170 = F_wc_InitSha512_ex(m, l0, v22, int32(-2))
								mBase = m.M
								v171 = v170
								if v171 != 0 {
									v174 = v171
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
									v174 = int32(0)
								}
							default:
								v174 = int32(-173)
							}
							if v174 == int32(0) {
								return int32(1)
							} else {
								F_WOLFSSL_ERROR_LINE(m, v174, int32(8449731), int32(1879), int32(8706523), int32(0))
								mBase = m.M
								v184 = m.ExcPending
								if v184 != 0 {
									return int32(0)
								} else {
									return v82
								}
							}
						} else {
							return v82
						}
					} else {
						if v93 != 0 {
							if v93 == int32(0) {
								v137 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v137)
								v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v139)
								v145 = int32(128)
								base.MemoryCopy(m, l0+int32(224), l0+int32(556), v145)
								base.MemoryCopy(m, l0+int32(352), l0+int32(684), v145)
								switch v139&int32(255) - int32(3) {
								case 0:
									v160 = F_wc_InitMd5_ex(m, l0, v22, int32(-2))
									mBase = m.M
									v171 = v160
									if v171 != 0 {
										v174 = v171
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
										v174 = int32(0)
									}
								case 1:
									v162 = F_wc_InitSha_ex(m, l0, v22, int32(-2))
									mBase = m.M
									v171 = v162
									if v171 != 0 {
										v174 = v171
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
										v174 = int32(0)
									}
								case 2:
									v164 = F_wc_InitSha224_ex(m, l0, v22, int32(-2))
									mBase = m.M
									v171 = v164
									if v171 != 0 {
										v174 = v171
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
										v174 = int32(0)
									}
								case 3:
									v166 = F_wc_InitSha256_ex(m, l0, v22, int32(-2))
									mBase = m.M
									v171 = v166
									if v171 != 0 {
										v174 = v171
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
										v174 = int32(0)
									}
								case 4:
									v168 = F_wc_InitSha384_ex(m, l0, v22, int32(-2))
									mBase = m.M
									v171 = v168
									if v171 != 0 {
										v174 = v171
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
										v174 = int32(0)
									}
								case 5:
									v170 = F_wc_InitSha512_ex(m, l0, v22, int32(-2))
									mBase = m.M
									v171 = v170
									if v171 != 0 {
										v174 = v171
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
										v174 = int32(0)
									}
								default:
									v174 = int32(-173)
								}
								if v174 == int32(0) {
									return int32(1)
								} else {
									F_WOLFSSL_ERROR_LINE(m, v174, int32(8449731), int32(1879), int32(8706523), int32(0))
									mBase = m.M
									v184 = m.ExcPending
									if v184 != 0 {
										return int32(0)
									} else {
										return v82
									}
								}
							} else {
								return v82
							}
						} else {
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
							v98 = F_wc_HmacSetKey_ex(m, l0, v96, l1, l2, int32(1))
							mBase = m.M
							if v98 != 0 {
								F_WOLFSSL_ERROR_LINE(m, v98, int32(8449731), int32(1843), int32(8706523), int32(0))
								mBase = m.M
								v106 = m.ExcPending
								if v106 != 0 {
									return int32(0)
								} else {
									if l0 != 0 {
										v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
										switch v107 - int32(5) {
										case 0:
											F_wc_Sha224Free(m, l0)
											mBase = m.M
										case 1:
											F_wc_Sha224Free(m, l0)
											mBase = m.M
										case 2:
											F_wc_Sha512Free(m, l0)
											mBase = m.M
										case 3:
											F_wc_Sha512Free(m, l0)
											mBase = m.M
										default:
										}
										v114 = base.AtomicFence(m)
										base.MemoryFill(m, l0, int32(0), int32(552))
										v118 = base.AtomicFence(m)
									} else {
									}
									return int32(0)
								}
							} else {
								v125 = int32(128)
								base.MemoryCopy(m, l0+int32(556), l0+int32(224), v125)
								base.MemoryCopy(m, l0+int32(684), l0+int32(352), v125)
								return int32(1)
							}
						}
					}
				} else {
					return int32(0)
				}
			}
		} else {
			return int32(0)
		}
	} else {
		if v14 == int32(0) {
			if v14 != 0 {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
				if l3 == int32(0) {
					v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
					if v69 != 0 {
						if l0 != 0 {
							v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
							switch v70 - int32(5) {
							case 0:
								F_wc_Sha224Free(m, l0)
								mBase = m.M
							case 1:
								F_wc_Sha224Free(m, l0)
								mBase = m.M
							case 2:
								F_wc_Sha512Free(m, l0)
								mBase = m.M
							case 3:
								F_wc_Sha512Free(m, l0)
								mBase = m.M
							default:
							}
							v77 = base.AtomicFence(m)
							base.MemoryFill(m, l0, int32(0), int32(552))
							v81 = base.AtomicFence(m)
						} else {
						}
					} else {
					}
					v82 = int32(0)
					if l0 == v82 {
						v93 = int32(-173)
					} else {
						v88 = int32(0)
						base.MemoryFill(m, l0, v88, int32(552))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v82
						v93 = v88
					}
					if l1 == int32(0) {
						if v93 == int32(0) {
							v137 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v137)
							v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v139)
							v145 = int32(128)
							base.MemoryCopy(m, l0+int32(224), l0+int32(556), v145)
							base.MemoryCopy(m, l0+int32(352), l0+int32(684), v145)
							switch v139&int32(255) - int32(3) {
							case 0:
								v160 = F_wc_InitMd5_ex(m, l0, v22, int32(-2))
								mBase = m.M
								v171 = v160
								if v171 != 0 {
									v174 = v171
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
									v174 = int32(0)
								}
							case 1:
								v162 = F_wc_InitSha_ex(m, l0, v22, int32(-2))
								mBase = m.M
								v171 = v162
								if v171 != 0 {
									v174 = v171
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
									v174 = int32(0)
								}
							case 2:
								v164 = F_wc_InitSha224_ex(m, l0, v22, int32(-2))
								mBase = m.M
								v171 = v164
								if v171 != 0 {
									v174 = v171
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
									v174 = int32(0)
								}
							case 3:
								v166 = F_wc_InitSha256_ex(m, l0, v22, int32(-2))
								mBase = m.M
								v171 = v166
								if v171 != 0 {
									v174 = v171
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
									v174 = int32(0)
								}
							case 4:
								v168 = F_wc_InitSha384_ex(m, l0, v22, int32(-2))
								mBase = m.M
								v171 = v168
								if v171 != 0 {
									v174 = v171
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
									v174 = int32(0)
								}
							case 5:
								v170 = F_wc_InitSha512_ex(m, l0, v22, int32(-2))
								mBase = m.M
								v171 = v170
								if v171 != 0 {
									v174 = v171
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
									v174 = int32(0)
								}
							default:
								v174 = int32(-173)
							}
							if v174 == int32(0) {
								return int32(1)
							} else {
								F_WOLFSSL_ERROR_LINE(m, v174, int32(8449731), int32(1879), int32(8706523), int32(0))
								mBase = m.M
								v184 = m.ExcPending
								if v184 != 0 {
									return int32(0)
								} else {
									return v82
								}
							}
						} else {
							return v82
						}
					} else {
						if v93 != 0 {
							if v93 == int32(0) {
								v137 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v137)
								v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v139)
								v145 = int32(128)
								base.MemoryCopy(m, l0+int32(224), l0+int32(556), v145)
								base.MemoryCopy(m, l0+int32(352), l0+int32(684), v145)
								switch v139&int32(255) - int32(3) {
								case 0:
									v160 = F_wc_InitMd5_ex(m, l0, v22, int32(-2))
									mBase = m.M
									v171 = v160
									if v171 != 0 {
										v174 = v171
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
										v174 = int32(0)
									}
								case 1:
									v162 = F_wc_InitSha_ex(m, l0, v22, int32(-2))
									mBase = m.M
									v171 = v162
									if v171 != 0 {
										v174 = v171
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
										v174 = int32(0)
									}
								case 2:
									v164 = F_wc_InitSha224_ex(m, l0, v22, int32(-2))
									mBase = m.M
									v171 = v164
									if v171 != 0 {
										v174 = v171
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
										v174 = int32(0)
									}
								case 3:
									v166 = F_wc_InitSha256_ex(m, l0, v22, int32(-2))
									mBase = m.M
									v171 = v166
									if v171 != 0 {
										v174 = v171
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
										v174 = int32(0)
									}
								case 4:
									v168 = F_wc_InitSha384_ex(m, l0, v22, int32(-2))
									mBase = m.M
									v171 = v168
									if v171 != 0 {
										v174 = v171
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
										v174 = int32(0)
									}
								case 5:
									v170 = F_wc_InitSha512_ex(m, l0, v22, int32(-2))
									mBase = m.M
									v171 = v170
									if v171 != 0 {
										v174 = v171
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
										v174 = int32(0)
									}
								default:
									v174 = int32(-173)
								}
								if v174 == int32(0) {
									return int32(1)
								} else {
									F_WOLFSSL_ERROR_LINE(m, v174, int32(8449731), int32(1879), int32(8706523), int32(0))
									mBase = m.M
									v184 = m.ExcPending
									if v184 != 0 {
										return int32(0)
									} else {
										return v82
									}
								}
							} else {
								return v82
							}
						} else {
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
							v98 = F_wc_HmacSetKey_ex(m, l0, v96, l1, l2, int32(1))
							mBase = m.M
							if v98 != 0 {
								F_WOLFSSL_ERROR_LINE(m, v98, int32(8449731), int32(1843), int32(8706523), int32(0))
								mBase = m.M
								v106 = m.ExcPending
								if v106 != 0 {
									return int32(0)
								} else {
									if l0 != 0 {
										v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
										switch v107 - int32(5) {
										case 0:
											F_wc_Sha224Free(m, l0)
											mBase = m.M
										case 1:
											F_wc_Sha224Free(m, l0)
											mBase = m.M
										case 2:
											F_wc_Sha512Free(m, l0)
											mBase = m.M
										case 3:
											F_wc_Sha512Free(m, l0)
											mBase = m.M
										default:
										}
										v114 = base.AtomicFence(m)
										base.MemoryFill(m, l0, int32(0), int32(552))
										v118 = base.AtomicFence(m)
									} else {
									}
									return int32(0)
								}
							} else {
								v125 = int32(128)
								base.MemoryCopy(m, l0+int32(556), l0+int32(224), v125)
								base.MemoryCopy(m, l0+int32(684), l0+int32(352), v125)
								return int32(1)
							}
						}
					}
				} else {
					v29 = F_strcmp(m, l3, int32(8810609))
					mBase = m.M
					if v29 == int32(0) {
						v61 = int32(6)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(552))), 0, 4))) = v61
						v64 = int32(0)
					} else {
						v33 = int32(4)
						v35 = F_strcmp(m, l3, int32(8799805))
						mBase = m.M
						if v35 == int32(0) {
							v61 = v33
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(552))), 0, 4))) = v61
							v64 = int32(0)
						} else {
							v39 = F_strcmp(m, l3, int32(8817347))
							mBase = m.M
							if v39 == int32(0) {
								v61 = v33
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(552))), 0, 4))) = v61
								v64 = int32(0)
							} else {
								v43 = F_strcmp(m, l3, int32(8813221))
								mBase = m.M
								if v43 == int32(0) {
									v61 = int32(5)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(552))), 0, 4))) = v61
									v64 = int32(0)
								} else {
									v48 = F_strcmp(m, l3, int32(8812810))
									mBase = m.M
									if v48 == int32(0) {
										v61 = int32(7)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(552))), 0, 4))) = v61
										v64 = int32(0)
									} else {
										v53 = F_strcmp(m, l3, int32(8816124))
										mBase = m.M
										if v53 == int32(0) {
											v61 = int32(8)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(552))), 0, 4))) = v61
											v64 = int32(0)
										} else {
											v59 = F_strcmp(m, l3, int32(8811604))
											mBase = m.M
											if v59 != 0 {
												v64 = int32(-173)
											} else {
												v61 = int32(3)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(552))), 0, 4))) = v61
												v64 = int32(0)
											}
										}
									}
								}
							}
						}
					}
					if v64 == int32(0) {
						v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
						if v69 != 0 {
							if l0 != 0 {
								v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
								switch v70 - int32(5) {
								case 0:
									F_wc_Sha224Free(m, l0)
									mBase = m.M
								case 1:
									F_wc_Sha224Free(m, l0)
									mBase = m.M
								case 2:
									F_wc_Sha512Free(m, l0)
									mBase = m.M
								case 3:
									F_wc_Sha512Free(m, l0)
									mBase = m.M
								default:
								}
								v77 = base.AtomicFence(m)
								base.MemoryFill(m, l0, int32(0), int32(552))
								v81 = base.AtomicFence(m)
							} else {
							}
						} else {
						}
						v82 = int32(0)
						if l0 == v82 {
							v93 = int32(-173)
						} else {
							v88 = int32(0)
							base.MemoryFill(m, l0, v88, int32(552))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v82
							v93 = v88
						}
						if l1 == int32(0) {
							if v93 == int32(0) {
								v137 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v137)
								v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v139)
								v145 = int32(128)
								base.MemoryCopy(m, l0+int32(224), l0+int32(556), v145)
								base.MemoryCopy(m, l0+int32(352), l0+int32(684), v145)
								switch v139&int32(255) - int32(3) {
								case 0:
									v160 = F_wc_InitMd5_ex(m, l0, v22, int32(-2))
									mBase = m.M
									v171 = v160
									if v171 != 0 {
										v174 = v171
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
										v174 = int32(0)
									}
								case 1:
									v162 = F_wc_InitSha_ex(m, l0, v22, int32(-2))
									mBase = m.M
									v171 = v162
									if v171 != 0 {
										v174 = v171
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
										v174 = int32(0)
									}
								case 2:
									v164 = F_wc_InitSha224_ex(m, l0, v22, int32(-2))
									mBase = m.M
									v171 = v164
									if v171 != 0 {
										v174 = v171
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
										v174 = int32(0)
									}
								case 3:
									v166 = F_wc_InitSha256_ex(m, l0, v22, int32(-2))
									mBase = m.M
									v171 = v166
									if v171 != 0 {
										v174 = v171
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
										v174 = int32(0)
									}
								case 4:
									v168 = F_wc_InitSha384_ex(m, l0, v22, int32(-2))
									mBase = m.M
									v171 = v168
									if v171 != 0 {
										v174 = v171
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
										v174 = int32(0)
									}
								case 5:
									v170 = F_wc_InitSha512_ex(m, l0, v22, int32(-2))
									mBase = m.M
									v171 = v170
									if v171 != 0 {
										v174 = v171
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
										v174 = int32(0)
									}
								default:
									v174 = int32(-173)
								}
								if v174 == int32(0) {
									return int32(1)
								} else {
									F_WOLFSSL_ERROR_LINE(m, v174, int32(8449731), int32(1879), int32(8706523), int32(0))
									mBase = m.M
									v184 = m.ExcPending
									if v184 != 0 {
										return int32(0)
									} else {
										return v82
									}
								}
							} else {
								return v82
							}
						} else {
							if v93 != 0 {
								if v93 == int32(0) {
									v137 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v137)
									v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v139)
									v145 = int32(128)
									base.MemoryCopy(m, l0+int32(224), l0+int32(556), v145)
									base.MemoryCopy(m, l0+int32(352), l0+int32(684), v145)
									switch v139&int32(255) - int32(3) {
									case 0:
										v160 = F_wc_InitMd5_ex(m, l0, v22, int32(-2))
										mBase = m.M
										v171 = v160
										if v171 != 0 {
											v174 = v171
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
											v174 = int32(0)
										}
									case 1:
										v162 = F_wc_InitSha_ex(m, l0, v22, int32(-2))
										mBase = m.M
										v171 = v162
										if v171 != 0 {
											v174 = v171
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
											v174 = int32(0)
										}
									case 2:
										v164 = F_wc_InitSha224_ex(m, l0, v22, int32(-2))
										mBase = m.M
										v171 = v164
										if v171 != 0 {
											v174 = v171
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
											v174 = int32(0)
										}
									case 3:
										v166 = F_wc_InitSha256_ex(m, l0, v22, int32(-2))
										mBase = m.M
										v171 = v166
										if v171 != 0 {
											v174 = v171
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
											v174 = int32(0)
										}
									case 4:
										v168 = F_wc_InitSha384_ex(m, l0, v22, int32(-2))
										mBase = m.M
										v171 = v168
										if v171 != 0 {
											v174 = v171
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
											v174 = int32(0)
										}
									case 5:
										v170 = F_wc_InitSha512_ex(m, l0, v22, int32(-2))
										mBase = m.M
										v171 = v170
										if v171 != 0 {
											v174 = v171
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
											v174 = int32(0)
										}
									default:
										v174 = int32(-173)
									}
									if v174 == int32(0) {
										return int32(1)
									} else {
										F_WOLFSSL_ERROR_LINE(m, v174, int32(8449731), int32(1879), int32(8706523), int32(0))
										mBase = m.M
										v184 = m.ExcPending
										if v184 != 0 {
											return int32(0)
										} else {
											return v82
										}
									}
								} else {
									return v82
								}
							} else {
								v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
								v98 = F_wc_HmacSetKey_ex(m, l0, v96, l1, l2, int32(1))
								mBase = m.M
								if v98 != 0 {
									F_WOLFSSL_ERROR_LINE(m, v98, int32(8449731), int32(1843), int32(8706523), int32(0))
									mBase = m.M
									v106 = m.ExcPending
									if v106 != 0 {
										return int32(0)
									} else {
										if l0 != 0 {
											v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
											switch v107 - int32(5) {
											case 0:
												F_wc_Sha224Free(m, l0)
												mBase = m.M
											case 1:
												F_wc_Sha224Free(m, l0)
												mBase = m.M
											case 2:
												F_wc_Sha512Free(m, l0)
												mBase = m.M
											case 3:
												F_wc_Sha512Free(m, l0)
												mBase = m.M
											default:
											}
											v114 = base.AtomicFence(m)
											base.MemoryFill(m, l0, int32(0), int32(552))
											v118 = base.AtomicFence(m)
										} else {
										}
										return int32(0)
									}
								} else {
									v125 = int32(128)
									base.MemoryCopy(m, l0+int32(556), l0+int32(224), v125)
									base.MemoryCopy(m, l0+int32(684), l0+int32(352), v125)
									return int32(1)
								}
							}
						}
					} else {
						return int32(0)
					}
				}
			} else {
				return int32(0)
			}
		} else {
			v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
			if v17 != 0 {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
				if l3 == int32(0) {
					v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
					if v69 != 0 {
						if l0 != 0 {
							v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
							switch v70 - int32(5) {
							case 0:
								F_wc_Sha224Free(m, l0)
								mBase = m.M
							case 1:
								F_wc_Sha224Free(m, l0)
								mBase = m.M
							case 2:
								F_wc_Sha512Free(m, l0)
								mBase = m.M
							case 3:
								F_wc_Sha512Free(m, l0)
								mBase = m.M
							default:
							}
							v77 = base.AtomicFence(m)
							base.MemoryFill(m, l0, int32(0), int32(552))
							v81 = base.AtomicFence(m)
						} else {
						}
					} else {
					}
					v82 = int32(0)
					if l0 == v82 {
						v93 = int32(-173)
					} else {
						v88 = int32(0)
						base.MemoryFill(m, l0, v88, int32(552))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v82
						v93 = v88
					}
					if l1 == int32(0) {
						if v93 == int32(0) {
							v137 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v137)
							v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v139)
							v145 = int32(128)
							base.MemoryCopy(m, l0+int32(224), l0+int32(556), v145)
							base.MemoryCopy(m, l0+int32(352), l0+int32(684), v145)
							switch v139&int32(255) - int32(3) {
							case 0:
								v160 = F_wc_InitMd5_ex(m, l0, v22, int32(-2))
								mBase = m.M
								v171 = v160
								if v171 != 0 {
									v174 = v171
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
									v174 = int32(0)
								}
							case 1:
								v162 = F_wc_InitSha_ex(m, l0, v22, int32(-2))
								mBase = m.M
								v171 = v162
								if v171 != 0 {
									v174 = v171
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
									v174 = int32(0)
								}
							case 2:
								v164 = F_wc_InitSha224_ex(m, l0, v22, int32(-2))
								mBase = m.M
								v171 = v164
								if v171 != 0 {
									v174 = v171
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
									v174 = int32(0)
								}
							case 3:
								v166 = F_wc_InitSha256_ex(m, l0, v22, int32(-2))
								mBase = m.M
								v171 = v166
								if v171 != 0 {
									v174 = v171
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
									v174 = int32(0)
								}
							case 4:
								v168 = F_wc_InitSha384_ex(m, l0, v22, int32(-2))
								mBase = m.M
								v171 = v168
								if v171 != 0 {
									v174 = v171
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
									v174 = int32(0)
								}
							case 5:
								v170 = F_wc_InitSha512_ex(m, l0, v22, int32(-2))
								mBase = m.M
								v171 = v170
								if v171 != 0 {
									v174 = v171
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
									v174 = int32(0)
								}
							default:
								v174 = int32(-173)
							}
							if v174 == int32(0) {
								return int32(1)
							} else {
								F_WOLFSSL_ERROR_LINE(m, v174, int32(8449731), int32(1879), int32(8706523), int32(0))
								mBase = m.M
								v184 = m.ExcPending
								if v184 != 0 {
									return int32(0)
								} else {
									return v82
								}
							}
						} else {
							return v82
						}
					} else {
						if v93 != 0 {
							if v93 == int32(0) {
								v137 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v137)
								v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v139)
								v145 = int32(128)
								base.MemoryCopy(m, l0+int32(224), l0+int32(556), v145)
								base.MemoryCopy(m, l0+int32(352), l0+int32(684), v145)
								switch v139&int32(255) - int32(3) {
								case 0:
									v160 = F_wc_InitMd5_ex(m, l0, v22, int32(-2))
									mBase = m.M
									v171 = v160
									if v171 != 0 {
										v174 = v171
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
										v174 = int32(0)
									}
								case 1:
									v162 = F_wc_InitSha_ex(m, l0, v22, int32(-2))
									mBase = m.M
									v171 = v162
									if v171 != 0 {
										v174 = v171
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
										v174 = int32(0)
									}
								case 2:
									v164 = F_wc_InitSha224_ex(m, l0, v22, int32(-2))
									mBase = m.M
									v171 = v164
									if v171 != 0 {
										v174 = v171
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
										v174 = int32(0)
									}
								case 3:
									v166 = F_wc_InitSha256_ex(m, l0, v22, int32(-2))
									mBase = m.M
									v171 = v166
									if v171 != 0 {
										v174 = v171
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
										v174 = int32(0)
									}
								case 4:
									v168 = F_wc_InitSha384_ex(m, l0, v22, int32(-2))
									mBase = m.M
									v171 = v168
									if v171 != 0 {
										v174 = v171
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
										v174 = int32(0)
									}
								case 5:
									v170 = F_wc_InitSha512_ex(m, l0, v22, int32(-2))
									mBase = m.M
									v171 = v170
									if v171 != 0 {
										v174 = v171
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
										v174 = int32(0)
									}
								default:
									v174 = int32(-173)
								}
								if v174 == int32(0) {
									return int32(1)
								} else {
									F_WOLFSSL_ERROR_LINE(m, v174, int32(8449731), int32(1879), int32(8706523), int32(0))
									mBase = m.M
									v184 = m.ExcPending
									if v184 != 0 {
										return int32(0)
									} else {
										return v82
									}
								}
							} else {
								return v82
							}
						} else {
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
							v98 = F_wc_HmacSetKey_ex(m, l0, v96, l1, l2, int32(1))
							mBase = m.M
							if v98 != 0 {
								F_WOLFSSL_ERROR_LINE(m, v98, int32(8449731), int32(1843), int32(8706523), int32(0))
								mBase = m.M
								v106 = m.ExcPending
								if v106 != 0 {
									return int32(0)
								} else {
									if l0 != 0 {
										v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
										switch v107 - int32(5) {
										case 0:
											F_wc_Sha224Free(m, l0)
											mBase = m.M
										case 1:
											F_wc_Sha224Free(m, l0)
											mBase = m.M
										case 2:
											F_wc_Sha512Free(m, l0)
											mBase = m.M
										case 3:
											F_wc_Sha512Free(m, l0)
											mBase = m.M
										default:
										}
										v114 = base.AtomicFence(m)
										base.MemoryFill(m, l0, int32(0), int32(552))
										v118 = base.AtomicFence(m)
									} else {
									}
									return int32(0)
								}
							} else {
								v125 = int32(128)
								base.MemoryCopy(m, l0+int32(556), l0+int32(224), v125)
								base.MemoryCopy(m, l0+int32(684), l0+int32(352), v125)
								return int32(1)
							}
						}
					}
				} else {
					v29 = F_strcmp(m, l3, int32(8810609))
					mBase = m.M
					if v29 == int32(0) {
						v61 = int32(6)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(552))), 0, 4))) = v61
						v64 = int32(0)
					} else {
						v33 = int32(4)
						v35 = F_strcmp(m, l3, int32(8799805))
						mBase = m.M
						if v35 == int32(0) {
							v61 = v33
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(552))), 0, 4))) = v61
							v64 = int32(0)
						} else {
							v39 = F_strcmp(m, l3, int32(8817347))
							mBase = m.M
							if v39 == int32(0) {
								v61 = v33
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(552))), 0, 4))) = v61
								v64 = int32(0)
							} else {
								v43 = F_strcmp(m, l3, int32(8813221))
								mBase = m.M
								if v43 == int32(0) {
									v61 = int32(5)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(552))), 0, 4))) = v61
									v64 = int32(0)
								} else {
									v48 = F_strcmp(m, l3, int32(8812810))
									mBase = m.M
									if v48 == int32(0) {
										v61 = int32(7)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(552))), 0, 4))) = v61
										v64 = int32(0)
									} else {
										v53 = F_strcmp(m, l3, int32(8816124))
										mBase = m.M
										if v53 == int32(0) {
											v61 = int32(8)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(552))), 0, 4))) = v61
											v64 = int32(0)
										} else {
											v59 = F_strcmp(m, l3, int32(8811604))
											mBase = m.M
											if v59 != 0 {
												v64 = int32(-173)
											} else {
												v61 = int32(3)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(552))), 0, 4))) = v61
												v64 = int32(0)
											}
										}
									}
								}
							}
						}
					}
					if v64 == int32(0) {
						v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
						if v69 != 0 {
							if l0 != 0 {
								v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
								switch v70 - int32(5) {
								case 0:
									F_wc_Sha224Free(m, l0)
									mBase = m.M
								case 1:
									F_wc_Sha224Free(m, l0)
									mBase = m.M
								case 2:
									F_wc_Sha512Free(m, l0)
									mBase = m.M
								case 3:
									F_wc_Sha512Free(m, l0)
									mBase = m.M
								default:
								}
								v77 = base.AtomicFence(m)
								base.MemoryFill(m, l0, int32(0), int32(552))
								v81 = base.AtomicFence(m)
							} else {
							}
						} else {
						}
						v82 = int32(0)
						if l0 == v82 {
							v93 = int32(-173)
						} else {
							v88 = int32(0)
							base.MemoryFill(m, l0, v88, int32(552))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v82
							v93 = v88
						}
						if l1 == int32(0) {
							if v93 == int32(0) {
								v137 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v137)
								v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v139)
								v145 = int32(128)
								base.MemoryCopy(m, l0+int32(224), l0+int32(556), v145)
								base.MemoryCopy(m, l0+int32(352), l0+int32(684), v145)
								switch v139&int32(255) - int32(3) {
								case 0:
									v160 = F_wc_InitMd5_ex(m, l0, v22, int32(-2))
									mBase = m.M
									v171 = v160
									if v171 != 0 {
										v174 = v171
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
										v174 = int32(0)
									}
								case 1:
									v162 = F_wc_InitSha_ex(m, l0, v22, int32(-2))
									mBase = m.M
									v171 = v162
									if v171 != 0 {
										v174 = v171
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
										v174 = int32(0)
									}
								case 2:
									v164 = F_wc_InitSha224_ex(m, l0, v22, int32(-2))
									mBase = m.M
									v171 = v164
									if v171 != 0 {
										v174 = v171
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
										v174 = int32(0)
									}
								case 3:
									v166 = F_wc_InitSha256_ex(m, l0, v22, int32(-2))
									mBase = m.M
									v171 = v166
									if v171 != 0 {
										v174 = v171
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
										v174 = int32(0)
									}
								case 4:
									v168 = F_wc_InitSha384_ex(m, l0, v22, int32(-2))
									mBase = m.M
									v171 = v168
									if v171 != 0 {
										v174 = v171
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
										v174 = int32(0)
									}
								case 5:
									v170 = F_wc_InitSha512_ex(m, l0, v22, int32(-2))
									mBase = m.M
									v171 = v170
									if v171 != 0 {
										v174 = v171
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
										v174 = int32(0)
									}
								default:
									v174 = int32(-173)
								}
								if v174 == int32(0) {
									return int32(1)
								} else {
									F_WOLFSSL_ERROR_LINE(m, v174, int32(8449731), int32(1879), int32(8706523), int32(0))
									mBase = m.M
									v184 = m.ExcPending
									if v184 != 0 {
										return int32(0)
									} else {
										return v82
									}
								}
							} else {
								return v82
							}
						} else {
							if v93 != 0 {
								if v93 == int32(0) {
									v137 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v137)
									v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v139)
									v145 = int32(128)
									base.MemoryCopy(m, l0+int32(224), l0+int32(556), v145)
									base.MemoryCopy(m, l0+int32(352), l0+int32(684), v145)
									switch v139&int32(255) - int32(3) {
									case 0:
										v160 = F_wc_InitMd5_ex(m, l0, v22, int32(-2))
										mBase = m.M
										v171 = v160
										if v171 != 0 {
											v174 = v171
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
											v174 = int32(0)
										}
									case 1:
										v162 = F_wc_InitSha_ex(m, l0, v22, int32(-2))
										mBase = m.M
										v171 = v162
										if v171 != 0 {
											v174 = v171
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
											v174 = int32(0)
										}
									case 2:
										v164 = F_wc_InitSha224_ex(m, l0, v22, int32(-2))
										mBase = m.M
										v171 = v164
										if v171 != 0 {
											v174 = v171
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
											v174 = int32(0)
										}
									case 3:
										v166 = F_wc_InitSha256_ex(m, l0, v22, int32(-2))
										mBase = m.M
										v171 = v166
										if v171 != 0 {
											v174 = v171
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
											v174 = int32(0)
										}
									case 4:
										v168 = F_wc_InitSha384_ex(m, l0, v22, int32(-2))
										mBase = m.M
										v171 = v168
										if v171 != 0 {
											v174 = v171
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
											v174 = int32(0)
										}
									case 5:
										v170 = F_wc_InitSha512_ex(m, l0, v22, int32(-2))
										mBase = m.M
										v171 = v170
										if v171 != 0 {
											v174 = v171
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v22
											v174 = int32(0)
										}
									default:
										v174 = int32(-173)
									}
									if v174 == int32(0) {
										return int32(1)
									} else {
										F_WOLFSSL_ERROR_LINE(m, v174, int32(8449731), int32(1879), int32(8706523), int32(0))
										mBase = m.M
										v184 = m.ExcPending
										if v184 != 0 {
											return int32(0)
										} else {
											return v82
										}
									}
								} else {
									return v82
								}
							} else {
								v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
								v98 = F_wc_HmacSetKey_ex(m, l0, v96, l1, l2, int32(1))
								mBase = m.M
								if v98 != 0 {
									F_WOLFSSL_ERROR_LINE(m, v98, int32(8449731), int32(1843), int32(8706523), int32(0))
									mBase = m.M
									v106 = m.ExcPending
									if v106 != 0 {
										return int32(0)
									} else {
										if l0 != 0 {
											v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
											switch v107 - int32(5) {
											case 0:
												F_wc_Sha224Free(m, l0)
												mBase = m.M
											case 1:
												F_wc_Sha224Free(m, l0)
												mBase = m.M
											case 2:
												F_wc_Sha512Free(m, l0)
												mBase = m.M
											case 3:
												F_wc_Sha512Free(m, l0)
												mBase = m.M
											default:
											}
											v114 = base.AtomicFence(m)
											base.MemoryFill(m, l0, int32(0), int32(552))
											v118 = base.AtomicFence(m)
										} else {
										}
										return int32(0)
									}
								} else {
									v125 = int32(128)
									base.MemoryCopy(m, l0+int32(556), l0+int32(224), v125)
									base.MemoryCopy(m, l0+int32(684), l0+int32(352), v125)
									return int32(1)
								}
							}
						}
					} else {
						return int32(0)
					}
				}
			} else {
				return int32(0)
			}
		}
	}
}
