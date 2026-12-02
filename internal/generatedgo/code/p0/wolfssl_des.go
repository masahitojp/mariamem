package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_DES_cbc_cksum(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v56 int64
	_ = v56
	var v59 int64
	_ = v59
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v92 int64
	_ = v92
	var v95 int32
	_ = v95
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	v6 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(160)
	m.G0 = v14
	if l0 == v6 {
		v128 = v6
		m.G0 = v14 + int32(160)
		return v128
	} else {
		if l1 == int32(0) {
			v128 = v6
			m.G0 = v14 + int32(160)
			return v128
		} else {
			if l3 == int32(0) {
				v128 = v6
				m.G0 = v14 + int32(160)
				return v128
			} else {
				if l4 == int32(0) {
					v128 = v6
					m.G0 = v14 + int32(160)
					return v128
				} else {
					v25 = base.I32_rem_s(l2, int32(8))
					if v25 == int32(0) {
						v43 = l0
						v44 = l2
						v46 = F_wolfSSL_Malloc(m, v44)
						mBase = m.M
						v47 = m.ExcPending
						if v47 != 0 {
							return int32(0)
						} else {
							if v46 != 0 {
								v49 = v14 + int32(16)
								v50 = int32(0)
								if v49 == v50 {
									if v49 == int32(0) {
									} else {
										v59 = int64(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 8))) = v59
									}
								} else {
									if l4 == int32(0) {
										if v49 == int32(0) {
										} else {
											v59 = int64(0)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 8))) = v59
										}
									} else {
										v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
										v59 = v56
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 8))) = v59
									}
								}
								F_DesSetKey(m, l3, v50, v14+int32(32))
								mBase = m.M
								v69 = base.I32_rem_s(v44, int32(8))
								v70 = v44 - v69
								v71 = F_wc_Des_CbcEncrypt(m, v14+int32(16), v46, v43, v70)
								mBase = m.M
								if v69 == int32(0) {
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 8))) = int64(0)
									if v69 != 0 {
										base.MemoryCopy(m, v14+int32(8), v70+v43, v69)
									} else {
									}
									v83 = int32(8)
									v86 = F_wc_Des_CbcEncrypt(m, v14+int32(16), v46+v70, v14+v83, v83)
									mBase = m.M
								}
								v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+v44-int32(8))), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v92
								F_wolfSSL_Free(m, v46)
								mBase = m.M
								v95 = m.ExcPending
								if v95 != 0 {
									return int32(0)
								} else {
									v121 = base.I32_wrap_i64(int64(base.Ui64(v92)>>(uint(int64(56))%64))) | (base.I32_wrap_i64(int64(base.Ui64(v92)>>(uint(int64(40))%64)))&int32(65280) | (base.I32_wrap_i64(int64(base.Ui64(v92)>>(uint(int64(24))%64)))&int32(16711680) | base.I32_wrap_i64(int64(base.Ui64(v92)>>(uint(int64(8))%64)))&int32(-16777216)))
									if l0 == v43 {
										v128 = v121
										m.G0 = v14 + int32(160)
										return v128
									} else {
										F_wolfSSL_Free(m, v43)
										mBase = m.M
										v124 = m.ExcPending
										if v124 != 0 {
											return int32(0)
										} else {
											v128 = v121
											m.G0 = v14 + int32(160)
											return v128
										}
									}
								}
							} else {
								v121 = int32(0)
								if l0 == v43 {
									v128 = v121
									m.G0 = v14 + int32(160)
									return v128
								} else {
									F_wolfSSL_Free(m, v43)
									mBase = m.M
									v124 = m.ExcPending
									if v124 != 0 {
										return int32(0)
									} else {
										v128 = v121
										m.G0 = v14 + int32(160)
										return v128
									}
								}
							}
						}
					} else {
						v29 = int32(8) - v25
						v30 = v29 + l2
						v31 = F_wolfSSL_Malloc(m, v30)
						mBase = m.M
						v34 = m.ExcPending
						if v34 != 0 {
							return int32(0)
						} else {
							if v31 == int32(0) {
								v128 = v6
								m.G0 = v14 + int32(160)
								return v128
							} else {
								if l2 != 0 {
									base.MemoryCopy(m, v31, l0, l2)
								} else {
								}
								if v29 == int32(0) {
									v43 = v31
									v44 = v30
								} else {
									base.MemoryFill(m, l2+v31, int32(0), v29)
									v43 = v31
									v44 = v30
								}
								v46 = F_wolfSSL_Malloc(m, v44)
								mBase = m.M
								v47 = m.ExcPending
								if v47 != 0 {
									return int32(0)
								} else {
									if v46 != 0 {
										v49 = v14 + int32(16)
										v50 = int32(0)
										if v49 == v50 {
											if v49 == int32(0) {
											} else {
												v59 = int64(0)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 8))) = v59
											}
										} else {
											if l4 == int32(0) {
												if v49 == int32(0) {
												} else {
													v59 = int64(0)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 8))) = v59
												}
											} else {
												v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
												v59 = v56
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 8))) = v59
											}
										}
										F_DesSetKey(m, l3, v50, v14+int32(32))
										mBase = m.M
										v69 = base.I32_rem_s(v44, int32(8))
										v70 = v44 - v69
										v71 = F_wc_Des_CbcEncrypt(m, v14+int32(16), v46, v43, v70)
										mBase = m.M
										if v69 == int32(0) {
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 8))) = int64(0)
											if v69 != 0 {
												base.MemoryCopy(m, v14+int32(8), v70+v43, v69)
											} else {
											}
											v83 = int32(8)
											v86 = F_wc_Des_CbcEncrypt(m, v14+int32(16), v46+v70, v14+v83, v83)
											mBase = m.M
										}
										v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+v44-int32(8))), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v92
										F_wolfSSL_Free(m, v46)
										mBase = m.M
										v95 = m.ExcPending
										if v95 != 0 {
											return int32(0)
										} else {
											v121 = base.I32_wrap_i64(int64(base.Ui64(v92)>>(uint(int64(56))%64))) | (base.I32_wrap_i64(int64(base.Ui64(v92)>>(uint(int64(40))%64)))&int32(65280) | (base.I32_wrap_i64(int64(base.Ui64(v92)>>(uint(int64(24))%64)))&int32(16711680) | base.I32_wrap_i64(int64(base.Ui64(v92)>>(uint(int64(8))%64)))&int32(-16777216)))
											if l0 == v43 {
												v128 = v121
												m.G0 = v14 + int32(160)
												return v128
											} else {
												F_wolfSSL_Free(m, v43)
												mBase = m.M
												v124 = m.ExcPending
												if v124 != 0 {
													return int32(0)
												} else {
													v128 = v121
													m.G0 = v14 + int32(160)
													return v128
												}
											}
										}
									} else {
										v121 = int32(0)
										if l0 == v43 {
											v128 = v121
											m.G0 = v14 + int32(160)
											return v128
										} else {
											F_wolfSSL_Free(m, v43)
											mBase = m.M
											v124 = m.ExcPending
											if v124 != 0 {
												return int32(0)
											} else {
												v128 = v121
												m.G0 = v14 + int32(160)
												return v128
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
func F_wolfSSL_DES_cbc_encrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v21 int64
	_ = v21
	var v24 int64
	_ = v24
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	v7 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(160)
	m.G0 = v10
	v13 = v10 + int32(16)
	if v13 == v7 {
		if v13 == int32(0) {
		} else {
			v24 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8))) = v24
		}
	} else {
		if l4 == int32(0) {
			if v13 == int32(0) {
			} else {
				v24 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8))) = v24
			}
		} else {
			v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
			v24 = v21
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8))) = v24
		}
	}
	F_DesSetKey(m, l3, base.B2i32(l5 == v7), v10+int32(32))
	mBase = m.M
	v32 = base.I32_rem_s(l2, int32(8))
	v33 = l2 - v32
	if l5 == int32(1) {
		v38 = F_wc_Des_CbcEncrypt(m, v10+int32(16), l1, l0, v33)
		mBase = m.M
		if v32 == int32(0) {
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = int64(0)
			if v32 != 0 {
				base.MemoryCopy(m, v10+int32(8), l0+v33, v32)
			} else {
			}
			v50 = int32(8)
			v53 = F_wc_Des_CbcEncrypt(m, v10+int32(16), l1+v33, v10+v50, v50)
			mBase = m.M
		}
	} else {
		v56 = F_wc_Des_CbcDecrypt(m, v10+int32(16), l1, l0, v33)
		mBase = m.M
		if v32 == int32(0) {
		} else {
			v61 = int32(8)
			v65 = F_wc_Des_CbcDecrypt(m, v10+int32(16), v10+v61, l0+v33, v61)
			mBase = m.M
			if v32 == int32(0) {
			} else {
				base.MemoryCopy(m, l1+v33, v10+int32(8), v32)
			}
		}
	}
	m.G0 = v10 + int32(160)
	return
}
func F_wolfSSL_DES_is_weak_key(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	v4 = int32(1)
	if l0 == int32(0) {
		v135 = v4
		return v135
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v7 <= int32(16843008) {
			if v7 <= int32(-33423872) {
				if v7 <= int32(-522133281) {
					if v7 == int32(-536748031) {
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v92 == int32(-251531007) {
							v135 = int32(1)
						} else {
							v135 = int32(0)
						}
						return v135
					} else {
						if v7 == int32(-534781921) {
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							if v108 == int32(-250679026) {
								v135 = int32(1)
							} else {
								v135 = int32(0)
							}
							return v135
						} else {
							return int32(0)
						}
					}
				} else {
					if v7 == int32(-522133280) {
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v73 != int32(-235802127) {
							return int32(0)
						} else {
							v135 = v4
							return v135
						}
					} else {
						if v7 == int32(-520167170) {
							v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							if v120 == int32(-234950146) {
								v135 = int32(1)
							} else {
								v135 = int32(0)
							}
							return v135
						} else {
							return int32(0)
						}
					}
				}
			} else {
				if v7 <= int32(-18809121) {
					if v7 == int32(-33423871) {
						v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v100 == int32(-33423871) {
							v135 = int32(1)
						} else {
							v135 = int32(0)
						}
						return v135
					} else {
						if v7 == int32(-31457761) {
							v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							if v116 == int32(-32571890) {
								v135 = int32(1)
							} else {
								v135 = int32(0)
							}
							return v135
						} else {
							return int32(0)
						}
					}
				} else {
					if v7 == int32(-18809120) {
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v129 != int32(-17694991) {
							v135 = int32(0)
						} else {
							v135 = int32(1)
						}
						return v135
					} else {
						if v7 == int32(-16843010) {
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							if v70 != int32(-16843010) {
								return int32(0)
							} else {
								v135 = v4
								return v135
							}
						} else {
							return int32(0)
						}
					}
				}
			}
		} else {
			if v7 <= int32(520167168) {
				if v7 <= int32(31457759) {
					if v7 == int32(16843009) {
						v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v123 == int32(16843009) {
							v135 = v4
							return v135
						} else {
							return int32(0)
						}
					} else {
						if v7 == int32(18809119) {
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							if v80 == int32(17694990) {
								v135 = int32(1)
							} else {
								v135 = int32(0)
							}
							return v135
						} else {
							return int32(0)
						}
					}
				} else {
					if v7 == int32(31457760) {
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v88 == int32(32571889) {
							v135 = int32(1)
						} else {
							v135 = int32(0)
						}
						return v135
					} else {
						if v7 == int32(33423870) {
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							if v96 == int32(33423870) {
								v135 = int32(1)
							} else {
								v135 = int32(0)
							}
							return v135
						} else {
							return int32(0)
						}
					}
				}
			} else {
				if v7 <= int32(534781919) {
					if v7 == int32(520167169) {
						v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v84 == int32(234950145) {
							v135 = int32(1)
						} else {
							v135 = int32(0)
						}
						return v135
					} else {
						if v7 == int32(522133279) {
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							if v76 != int32(235802126) {
								return int32(0)
							} else {
								v135 = v4
								return v135
							}
						} else {
							return int32(0)
						}
					}
				} else {
					if v7 == int32(534781920) {
						v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v104 == int32(250679025) {
							v135 = int32(1)
						} else {
							v135 = int32(0)
						}
						return v135
					} else {
						if v7 == int32(536748030) {
							v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							if v112 == int32(251531006) {
								v135 = int32(1)
							} else {
								v135 = int32(0)
							}
							return v135
						} else {
							return int32(0)
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_DES_set_key(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int64
	_ = v7
	if l0 == int32(0) {
	} else {
		if l1 == int32(0) {
		} else {
			v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v7
		}
	}
	return int32(0)
}
