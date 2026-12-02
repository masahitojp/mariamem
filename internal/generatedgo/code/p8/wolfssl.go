package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_Atomic_Int_FetchSub(m *base.Module, l0 int32, l1 int32) int32 {
	var v4 int32
	_ = v4
	v4 = base.AtomicRmwSub32(m, l0, int32(0), l1)
	return v4
}
func F_wolfSSL_BUF_MEM_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	if l0 != 0 {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v3 != 0 {
			F_wolfSSL_Free(m, v3)
			mBase = m.M
			v5 = m.ExcPending
			if v5 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
				F_wolfSSL_Free(m, l0)
				mBase = m.M
				v11 = m.ExcPending
				if v11 != 0 {
					return
				} else {
					return
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
			F_wolfSSL_Free(m, l0)
			mBase = m.M
			v11 = m.ExcPending
			if v11 != 0 {
				return
			} else {
				return
			}
		}
	} else {
		return
	}
}
func F_wolfSSL_BUF_MEM_grow(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	v3 = int32(0)
	if l0 == v3 {
		v47 = v3
		return v47
	} else {
		if l1 < int32(0) {
			v47 = v3
			return v47
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if base.Ui32(l1) < base.Ui32(v9) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
				v47 = l1
				return v47
			} else {
				v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if base.Ui32(l1) <= base.Ui32(v11) {
					v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					if v13 == int32(0) {
					} else {
						v36 = v9
						v38 = v9 + v13
						v39 = l1 - v36
						if v39 == int32(0) {
						} else {
							base.MemoryFill(m, v38, int32(0), v39)
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
					v47 = l1
					return v47
				} else {
					v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v18 = int32(3)
					v21 = base.I32_div_u_s(l1+v18, v18)
					v23 = v21 << (uint(int32(2)) % 32)
					v24 = F_wolfSSL_Realloc(m, v17, v23)
					mBase = m.M
					v27 = m.ExcPending
					if v27 != 0 {
						return int32(0)
					} else {
						if v24 == int32(0) {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v23
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v24
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v36 = v34
							v38 = v24 + v34
							v39 = l1 - v36
							if v39 == int32(0) {
							} else {
								base.MemoryFill(m, v38, int32(0), v39)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
							v47 = l1
							return v47
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_CONF_cmd(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	v4 = int32(0)
	if l0 == v4 {
		v27 = v4
		return v27
	} else {
		if l1 == int32(0) {
			v27 = v4
			return v27
		} else {
			v9 = int32(-2)
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v11 = F_wolfssl_conf_find_cmd(m, v10, l1)
			mBase = m.M
			if v11 == int32(0) {
				v27 = v9
				return v27
			} else {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
				if v14 == int32(0) {
					v27 = v9
					return v27
				} else {
					v17 = m.T0[v14].(func(*base.Module, int32, int32) int32)(m, l0, l2)
					mBase = m.M
					v20 = m.ExcPending
					if v20 != 0 {
						return int32(0)
					} else {
						if int32(-3) <= v17 {
							v24 = v17
						} else {
							v24 = int32(0)
						}
						v27 = v24
						return v27
					}
				}
			}
		}
	}
}
func F_wolfSSL_CRYPTO_free(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var v5 int32
	_ = v5
	if l0 != 0 {
		F_wolfSSL_Free(m, l0)
		v5 = m.ExcPending
		if v5 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}
func F_wolfSSL_CertManagerCheckCRL(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24, v24__h uint64
	_, _ = v24, v24__h
	var v25 int32
	_ = v25
	var v28, v28__h uint64
	_, _ = v28, v28__h
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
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
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	v6 = m.G0
	v8 = v6 - int32(1424)
	m.G0 = v8
	v10 = int32(-173)
	if l0 == int32(0) {
		v78 = v10
		m.G0 = v8 + int32(1424)
		return v78
	} else {
		if l1 == int32(0) {
			v78 = v10
			m.G0 = v8 + int32(1424)
			return v78
		} else {
			if l2 <= int32(0) {
				v78 = v10
				m.G0 = v8 + int32(1424)
				return v78
			} else {
				v17 = int32(1)
				v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))))
				if v18&v17 == int32(0) {
					v78 = v17
					m.G0 = v8 + int32(1424)
					return v78
				} else {
					v23 = int32(0)
					v24, v24__h = 0x0, 0x0
					if v8 != 0 {
						v25 = int32(0)
						base.MemoryFill(m, v8, v25, int32(1420))
						v28, v28__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v8, int32(1272), v28, v28__h)
						v31 = int32(12)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1148, 1))) = uint8(v31)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1136, 1))) = uint8(v31)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1124, 1))) = uint8(v31)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1112, 1))) = uint8(v31)
						v39 = int32(19)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1100, 1))) = uint8(v39)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1088, 1))) = uint8(v31)
						v43 = int32(127)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1006, 2))) = uint16(v43)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 856, 4))) = v23
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 852, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 844, 4))) = l1
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 116, 1))) = uint8(v31)
						base.Simd_p_v128_store(m, v8, int32(1256), v24, v24__h)
						base.Simd_p_v128_store(m, v8, int32(1288), v24, v24__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1304, 4))) = v25
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1252, 4))) = v23
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1276, 4))) = int32(-2)
					} else {
					}
					v59 = int32(0)
					v62 = F_ParseCertRelative(m, v8, v59, int32(2), l0, v59)
					mBase = m.M
					v65 = m.ExcPending
					if v65 != 0 {
						return int32(0)
					} else {
						if v62 == int32(0) {
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
							v69 = F_CheckCertCRL(m, v68, v8)
							mBase = m.M
							v70 = m.ExcPending
							if v70 != 0 {
								return int32(0)
							} else {
								v71 = v69
								v72 = int32(1)
								if base.Ui32(v71) <= base.Ui32(v72) {
									v75 = v72
								} else {
									v75 = v71
								}
								F_FreeDecodedCert(m, v8)
								mBase = m.M
								v77 = m.ExcPending
								if v77 != 0 {
									return int32(0)
								} else {
									v78 = v75
									m.G0 = v8 + int32(1424)
									return v78
								}
							}
						} else {
							v71 = v62
							v72 = int32(1)
							if base.Ui32(v71) <= base.Ui32(v72) {
								v75 = v72
							} else {
								v75 = v71
							}
							F_FreeDecodedCert(m, v8)
							mBase = m.M
							v77 = m.ExcPending
							if v77 != 0 {
								return int32(0)
							} else {
								v78 = v75
								m.G0 = v8 + int32(1424)
								return v78
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_CertManagerDisableCRL(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))))
		v8 = v6 & int32(252)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))) = uint8(v8)
		return int32(1)
	}
}
func F_wolfSSL_CertManagerUnloadIntermediateCerts(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v8 = l0 + int32(92)
		v11 = F___pthread_mutex_lock(m, v8)
		mBase = m.M
		if v11 != 0 {
			return int32(-106)
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
			F_FreeSignerTableType(m, l0, int32(11), int32(2), v17)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				v24 = F___pthread_mutex_unlock(m, v8)
				mBase = m.M
				return int32(1)
			}
		}
	}
}
func F_wolfSSL_CondEnd(m *base.Module, l0 int32) int32 {
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v8 = F___pthread_mutex_unlock(m, l0)
		if v8 != 0 {
			v9 = int32(-106)
		} else {
			v9 = int32(0)
		}
		return v9
	}
}
func F_wolfSSL_FreeArrays(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	if l0 == int32(0) {
		return
	} else {
		v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 1))))
		if v4 != int32(16) {
			return
		} else {
			v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v7 & int32(-2049)
			F_FreeArrays(m, l0, int32(1))
			mBase = m.M
			v13 = m.ExcPending
			if v13 != 0 {
				return
			} else {
				return
			}
		}
	}
}
func F_wolfSSL_GetHmacMaxSize(m *base.Module) int32 {
	return int32(64)
}
func F_wolfSSL_GetRNG(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
		return v6
	}
}
func F_wolfSSL_HmacCopy(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v197, v197__h uint64
	_, _ = v197, v197__h
	var v200 int32
	_ = v200
	var v201, v201__h uint64
	_, _ = v201, v201__h
	var v204 int32
	_ = v204
	var v205, v205__h uint64
	_, _ = v205, v205__h
	var v208 int32
	_ = v208
	var v209, v209__h uint64
	_, _ = v209, v209__h
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	v3 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 544, 4)))
	if l0 == v3 {
		v15 = int32(-173)
	} else {
		v10 = int32(0)
		base.MemoryFill(m, l0, v10, int32(552))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v5
		v15 = v10
	}
	if v15 != 0 {
		v218 = v3
	} else {
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 548, 1))))
		switch v16 - int32(3) {
		case 0:
			v20 = int32(-173)
			if l1 == int32(0) {
				v28 = v20
			} else {
				if l0 == int32(0) {
					v28 = v20
				} else {
					base.MemoryCopy(m, l0, l1, int32(96))
					v28 = int32(0)
				}
			}
			v183 = v28
			if v183 != 0 {
				v218 = v3
			} else {
				v184 = int32(224)
				v188 = int32(128)
				base.MemoryCopy(m, l0+v184, l1+v184, v188)
				v190 = int32(352)
				base.MemoryCopy(m, l0+v190, l1+v190, v188)
				v196 = int32(528)
				v200 = int32(512)
				v204 = int32(496)
				v208 = int32(480)
				v197, v197__h, v201, v201__h, v205, v205__h, v209, v209__h = base.Simd_p_fx19(m, l1, v196, l0, v200, v204, v208)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v5
				v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 548, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v213)
				v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 549, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v215)
				v218 = int32(1)
			}
		case 1:
			v30 = int32(-173)
			if l1 == int32(0) {
				v38 = v30
			} else {
				if l0 == int32(0) {
					v38 = v30
				} else {
					base.MemoryCopy(m, l0, l1, int32(100))
					v38 = int32(0)
				}
			}
			v183 = v38
			if v183 != 0 {
				v218 = v3
			} else {
				v184 = int32(224)
				v188 = int32(128)
				base.MemoryCopy(m, l0+v184, l1+v184, v188)
				v190 = int32(352)
				base.MemoryCopy(m, l0+v190, l1+v190, v188)
				v196 = int32(528)
				v200 = int32(512)
				v204 = int32(496)
				v208 = int32(480)
				v197, v197__h, v201, v201__h, v205, v205__h, v209, v209__h = base.Simd_p_fx19(m, l1, v196, l0, v200, v204, v208)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v5
				v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 548, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v213)
				v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 549, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v215)
				v218 = int32(1)
			}
		case 2:
			v41 = int32(-173)
			if l1 == int32(0) {
				v73 = v41
			} else {
				if l0 == int32(0) {
					v73 = v41
				} else {
					v46 = base.AtomicFence(m)
					v48 = l0 & int32(3)
					if v48 == int32(0) {
						base.MemoryFill(m, l0, int32(0), int32(112))
					} else {
						v55 = int32(4) - v48
						if v55 != 0 {
							base.MemoryFill(m, l0, int32(0), v55)
						} else {
						}
						v58 = l0 + v55
						v59 = int32(0)
						base.MemoryFill(m, v58, v59, int32(108))
						if v48 == v59 {
						} else {
							base.MemoryFill(m, v58+int32(108), int32(0), v48)
						}
					}
					v69 = base.AtomicFence(m)
					base.MemoryCopy(m, l0, l1, int32(112))
					v73 = int32(0)
				}
			}
			v183 = v73
			if v183 != 0 {
				v218 = v3
			} else {
				v184 = int32(224)
				v188 = int32(128)
				base.MemoryCopy(m, l0+v184, l1+v184, v188)
				v190 = int32(352)
				base.MemoryCopy(m, l0+v190, l1+v190, v188)
				v196 = int32(528)
				v200 = int32(512)
				v204 = int32(496)
				v208 = int32(480)
				v197, v197__h, v201, v201__h, v205, v205__h, v209, v209__h = base.Simd_p_fx19(m, l1, v196, l0, v200, v204, v208)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v5
				v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 548, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v213)
				v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 549, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v215)
				v218 = int32(1)
			}
		case 3:
			v77 = int32(-173)
			if l1 == int32(0) {
				v109 = v77
			} else {
				if l0 == int32(0) {
					v109 = v77
				} else {
					v82 = base.AtomicFence(m)
					v84 = l0 & int32(3)
					if v84 == int32(0) {
						base.MemoryFill(m, l0, int32(0), int32(112))
					} else {
						v91 = int32(4) - v84
						if v91 != 0 {
							base.MemoryFill(m, l0, int32(0), v91)
						} else {
						}
						v94 = l0 + v91
						v95 = int32(0)
						base.MemoryFill(m, v94, v95, int32(108))
						if v84 == v95 {
						} else {
							base.MemoryFill(m, v94+int32(108), int32(0), v84)
						}
					}
					v105 = base.AtomicFence(m)
					base.MemoryCopy(m, l0, l1, int32(112))
					v109 = int32(0)
				}
			}
			v183 = v109
			if v183 != 0 {
				v218 = v3
			} else {
				v184 = int32(224)
				v188 = int32(128)
				base.MemoryCopy(m, l0+v184, l1+v184, v188)
				v190 = int32(352)
				base.MemoryCopy(m, l0+v190, l1+v190, v188)
				v196 = int32(528)
				v200 = int32(512)
				v204 = int32(496)
				v208 = int32(480)
				v197, v197__h, v201, v201__h, v205, v205__h, v209, v209__h = base.Simd_p_fx19(m, l1, v196, l0, v200, v204, v208)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v5
				v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 548, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v213)
				v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 549, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v215)
				v218 = int32(1)
			}
		case 4:
			v113 = int32(-173)
			if l1 == int32(0) {
				v145 = v113
			} else {
				if l0 == int32(0) {
					v145 = v113
				} else {
					v118 = base.AtomicFence(m)
					v120 = l0 & int32(3)
					if v120 == int32(0) {
						base.MemoryFill(m, l0, int32(0), int32(224))
					} else {
						v127 = int32(4) - v120
						if v127 != 0 {
							base.MemoryFill(m, l0, int32(0), v127)
						} else {
						}
						v130 = l0 + v127
						v131 = int32(0)
						base.MemoryFill(m, v130, v131, int32(220))
						if v120 == v131 {
						} else {
							base.MemoryFill(m, v130+int32(220), int32(0), v120)
						}
					}
					v141 = base.AtomicFence(m)
					base.MemoryCopy(m, l0, l1, int32(224))
					v145 = int32(0)
				}
			}
			v183 = v145
			if v183 != 0 {
				v218 = v3
			} else {
				v184 = int32(224)
				v188 = int32(128)
				base.MemoryCopy(m, l0+v184, l1+v184, v188)
				v190 = int32(352)
				base.MemoryCopy(m, l0+v190, l1+v190, v188)
				v196 = int32(528)
				v200 = int32(512)
				v204 = int32(496)
				v208 = int32(480)
				v197, v197__h, v201, v201__h, v205, v205__h, v209, v209__h = base.Simd_p_fx19(m, l1, v196, l0, v200, v204, v208)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v5
				v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 548, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v213)
				v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 549, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v215)
				v218 = int32(1)
			}
		case 5:
			v149 = int32(-173)
			if l1 == int32(0) {
				v181 = v149
			} else {
				if l0 == int32(0) {
					v181 = v149
				} else {
					v154 = base.AtomicFence(m)
					v156 = l0 & int32(3)
					if v156 == int32(0) {
						base.MemoryFill(m, l0, int32(0), int32(224))
					} else {
						v163 = int32(4) - v156
						if v163 != 0 {
							base.MemoryFill(m, l0, int32(0), v163)
						} else {
						}
						v166 = l0 + v163
						v167 = int32(0)
						base.MemoryFill(m, v166, v167, int32(220))
						if v156 == v167 {
						} else {
							base.MemoryFill(m, v166+int32(220), int32(0), v156)
						}
					}
					v177 = base.AtomicFence(m)
					base.MemoryCopy(m, l0, l1, int32(224))
					v181 = int32(0)
				}
			}
			v183 = v181
			if v183 != 0 {
				v218 = v3
			} else {
				v184 = int32(224)
				v188 = int32(128)
				base.MemoryCopy(m, l0+v184, l1+v184, v188)
				v190 = int32(352)
				base.MemoryCopy(m, l0+v190, l1+v190, v188)
				v196 = int32(528)
				v200 = int32(512)
				v204 = int32(496)
				v208 = int32(480)
				v197, v197__h, v201, v201__h, v205, v205__h, v209, v209__h = base.Simd_p_fx19(m, l1, v196, l0, v200, v204, v208)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v5
				v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 548, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v213)
				v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 549, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v215)
				v218 = int32(1)
			}
		default:
			v218 = v3
		}
	}
	return v218
}
func F_wolfSSL_LoadCRLFile(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
		if v9 != 0 {
			v21 = v9 + int32(4)
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 328, 4)))
			if v13 != 0 {
				v18 = v13 + int32(4)
			} else {
				v18 = v12 + int32(104)
			}
			v21 = v18
		}
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
		v23 = F_wolfSSL_CertManagerLoadCRLFile(m, v22, l1, l2)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			return v23
		}
	}
}
func F_wolfSSL_NewSession(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F_wolfSSL_Malloc(m, int32(216))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		if v4 != 0 {
			base.MemoryFill(m, v4, int32(0), int32(216))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(8))), 0, 4))) = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 52, 4))) = l0
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 8))) = int64(-4294967293)
		} else {
		}
		return v4
	}
}
func F_wolfSSL_NewThread(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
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
	v5 = int32(-173)
	if l0 == int32(0) {
		v18 = v5
		return v18
	} else {
		if l1 == int32(0) {
			v18 = v5
			return v18
		} else {
			v11 = int32(0)
			v13 = F___wrap_pthread_create(m, l0, v11, l1, l2)
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				if v13 != 0 {
					v17 = int32(-125)
				} else {
					v17 = v11
				}
				v18 = v17
				return v18
			}
		}
	}
}
func F_wolfSSL_SHA256_Transform(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v32 int32
	_ = v32
	var v44 int32
	_ = v44
	var v56 int32
	_ = v56
	var v68 int32
	_ = v68
	var v80 int32
	_ = v80
	var v92 int32
	_ = v92
	var v104 int32
	_ = v104
	var v116 int32
	_ = v116
	var v128 int32
	_ = v128
	var v140 int32
	_ = v140
	var v152 int32
	_ = v152
	var v164 int32
	_ = v164
	var v176 int32
	_ = v176
	var v188 int32
	_ = v188
	var v202 int32
	_ = v202
	var v209 int32
	_ = v209
	if l0 == int32(0) {
	} else {
		if l1 == int32(0) {
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v9 = int32(16)
			v12 = int32(-16711936)
			v14 = int32(8)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(base.Ui32((v8^base.I32_rotr(v8, v9))&v12)>>(uint(v14)%32)) ^ base.I32_rotr(v8, v14)
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(base.Ui32((v20^base.I32_rotr(v20, v9))&v12)>>(uint(v14)%32)) ^ base.I32_rotr(v20, v14)
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(base.Ui32((v32^base.I32_rotr(v32, v9))&v12)>>(uint(v14)%32)) ^ base.I32_rotr(v32, v14)
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(base.Ui32((v44^base.I32_rotr(v44, v9))&v12)>>(uint(v14)%32)) ^ base.I32_rotr(v44, v14)
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = int32(base.Ui32((v56^base.I32_rotr(v56, v9))&v12)>>(uint(v14)%32)) ^ base.I32_rotr(v56, v14)
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = int32(base.Ui32((v68^base.I32_rotr(v68, v9))&v12)>>(uint(v14)%32)) ^ base.I32_rotr(v68, v14)
			v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(base.Ui32((v80^base.I32_rotr(v80, v9))&v12)>>(uint(v14)%32)) ^ base.I32_rotr(v80, v14)
			v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = int32(base.Ui32((v92^base.I32_rotr(v92, v9))&v12)>>(uint(v14)%32)) ^ base.I32_rotr(v92, v14)
			v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = int32(base.Ui32((v104^base.I32_rotr(v104, v9))&v12)>>(uint(v14)%32)) ^ base.I32_rotr(v104, v14)
			v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = int32(base.Ui32((v116^base.I32_rotr(v116, v9))&v12)>>(uint(v14)%32)) ^ base.I32_rotr(v116, v14)
			v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))) = int32(base.Ui32((v128^base.I32_rotr(v128, v9))&v12)>>(uint(v14)%32)) ^ base.I32_rotr(v128, v14)
			v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4))) = int32(base.Ui32((v140^base.I32_rotr(v140, v9))&v12)>>(uint(v14)%32)) ^ base.I32_rotr(v140, v14)
			v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = int32(base.Ui32((v152^base.I32_rotr(v152, v9))&v12)>>(uint(v14)%32)) ^ base.I32_rotr(v152, v14)
			v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4))) = int32(base.Ui32((v164^base.I32_rotr(v164, v9))&v12)>>(uint(v14)%32)) ^ base.I32_rotr(v164, v14)
			v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4))) = int32(base.Ui32((v176^base.I32_rotr(v176, v9))&v12)>>(uint(v14)%32)) ^ base.I32_rotr(v176, v14)
			v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = int32(base.Ui32((v188^base.I32_rotr(v188, v9))&v12)>>(uint(v14)%32)) ^ base.I32_rotr(v188, v14)
		}
	}
	v202 = int32(-173)
	if l0 == int32(0) {
		v209 = v202
	} else {
		if l1 == int32(0) {
			v209 = v202
		} else {
			F_Transform_Sha256(m, l0, l1)
			mBase = m.M
			v209 = int32(0)
		}
	}
	return base.B2i32(v209 == int32(0))
}
func F_wolfSSL_SHA_Transform(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v32 int32
	_ = v32
	var v44 int32
	_ = v44
	var v56 int32
	_ = v56
	var v68 int32
	_ = v68
	var v80 int32
	_ = v80
	var v92 int32
	_ = v92
	var v104 int32
	_ = v104
	var v116 int32
	_ = v116
	var v128 int32
	_ = v128
	var v140 int32
	_ = v140
	var v152 int32
	_ = v152
	var v164 int32
	_ = v164
	var v176 int32
	_ = v176
	var v188 int32
	_ = v188
	var v202 int32
	_ = v202
	var v209 int32
	_ = v209
	if l0 == int32(0) {
	} else {
		if l1 == int32(0) {
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v9 = int32(16)
			v12 = int32(-16711936)
			v14 = int32(8)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(base.Ui32((v8^base.I32_rotr(v8, v9))&v12)>>(uint(v14)%32)) ^ base.I32_rotr(v8, v14)
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(base.Ui32((v20^base.I32_rotr(v20, v9))&v12)>>(uint(v14)%32)) ^ base.I32_rotr(v20, v14)
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(base.Ui32((v32^base.I32_rotr(v32, v9))&v12)>>(uint(v14)%32)) ^ base.I32_rotr(v32, v14)
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(base.Ui32((v44^base.I32_rotr(v44, v9))&v12)>>(uint(v14)%32)) ^ base.I32_rotr(v44, v14)
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = int32(base.Ui32((v56^base.I32_rotr(v56, v9))&v12)>>(uint(v14)%32)) ^ base.I32_rotr(v56, v14)
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = int32(base.Ui32((v68^base.I32_rotr(v68, v9))&v12)>>(uint(v14)%32)) ^ base.I32_rotr(v68, v14)
			v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(base.Ui32((v80^base.I32_rotr(v80, v9))&v12)>>(uint(v14)%32)) ^ base.I32_rotr(v80, v14)
			v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = int32(base.Ui32((v92^base.I32_rotr(v92, v9))&v12)>>(uint(v14)%32)) ^ base.I32_rotr(v92, v14)
			v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = int32(base.Ui32((v104^base.I32_rotr(v104, v9))&v12)>>(uint(v14)%32)) ^ base.I32_rotr(v104, v14)
			v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = int32(base.Ui32((v116^base.I32_rotr(v116, v9))&v12)>>(uint(v14)%32)) ^ base.I32_rotr(v116, v14)
			v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))) = int32(base.Ui32((v128^base.I32_rotr(v128, v9))&v12)>>(uint(v14)%32)) ^ base.I32_rotr(v128, v14)
			v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4))) = int32(base.Ui32((v140^base.I32_rotr(v140, v9))&v12)>>(uint(v14)%32)) ^ base.I32_rotr(v140, v14)
			v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = int32(base.Ui32((v152^base.I32_rotr(v152, v9))&v12)>>(uint(v14)%32)) ^ base.I32_rotr(v152, v14)
			v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4))) = int32(base.Ui32((v164^base.I32_rotr(v164, v9))&v12)>>(uint(v14)%32)) ^ base.I32_rotr(v164, v14)
			v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4))) = int32(base.Ui32((v176^base.I32_rotr(v176, v9))&v12)>>(uint(v14)%32)) ^ base.I32_rotr(v176, v14)
			v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = int32(base.Ui32((v188^base.I32_rotr(v188, v9))&v12)>>(uint(v14)%32)) ^ base.I32_rotr(v188, v14)
		}
	}
	v202 = int32(-173)
	if l0 == int32(0) {
		v209 = v202
	} else {
		if l1 == int32(0) {
			v209 = v202
		} else {
			F_Transform_2(m, l0, l1)
			mBase = m.M
			v209 = int32(0)
		}
	}
	return base.B2i32(v209 == int32(0))
}
func F_wolfSSL_SHA_Update(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v4 int32
	_ = v4
	v4 = F_wc_ShaUpdate(m, l0, l1, l2)
	return base.B2i32(v4 == int32(0))
}
func F_wolfSSL_get_client_CA_list(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	if l0 == int32(0) {
		return int32(0)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
		if v7&int32(768) == int32(256) {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4536, 4)))
			return v12
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4528, 4)))
			if v14 != 0 {
				v17 = v14
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 64, 4)))
				v17 = v16
			}
			return v17
		}
	}
}
func F_wolfSSL_get_curve_name(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	v2 = int32(0)
	if l0 == v2 {
		v73 = v2
		return v73
	} else {
		v6 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 926, 2))))
		v10 = (v6 - int32(256)) & int32(65535)
		if base.Ui32(int32(5)) <= base.Ui32(v10) {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1004, 4)))
			if v13 == int32(0) {
				v73 = v2
				return v73
			} else {
				if v13 <= int32(2131000839) {
					if v13 == int32(0) {
						v45 = int32(-173)
					} else {
						if v13 != int32(1229554967) {
							if v13 != int32(1246332183) {
								v45 = int32(-174)
							} else {
								v38 = int32(18535316)
								v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
								v45 = v43
							}
						} else {
							v38 = int32(18535368)
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
							v45 = v43
						}
					}
				} else {
					switch v13 - int32(2131000840) {
					case 0:
						v38 = int32(18535472)
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
						v45 = v43
					case 1:
						v38 = int32(18535420)
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
						v45 = v43
					case 2:
						v38 = int32(18535264)
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
						v45 = v43
					default:
						v45 = int32(-174)
					}
				}
				v46 = int32(0)
				v48 = v45 - int32(4)
				if base.Ui32(int32(12)) < base.Ui32(v48) {
					v65 = v46
				} else {
					if int32(base.Ui32(int32(7177))>>(uint(v48)%32))&int32(1) == int32(0) {
						v65 = v46
					} else {
						v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(15954432))), 0, 1))))
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59*int32(52)+int32(18535264))), 8, 4)))
						v65 = v64
					}
				}
				return v65
			}
		} else {
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10<<(uint(int32(2))%32)+int32(18534064))), 0, 4)))
			v73 = v71
			return v73
		}
	}
}
func F_wolfSSL_get_peer_signature_nid(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	v3 = int32(0)
	if l0 == v3 {
		v19 = v3
	} else {
		if l1 == int32(0) {
			v19 = v3
		} else {
			v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 823, 1))))
			if base.Ui32(int32(9)) < base.Ui32(v8) {
				v19 = v3
			} else {
				v11 = int32(1)
				v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8<<(uint(v11)%32)+int32(15928632))), 0, 2))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v16
				v19 = v11
			}
		}
	}
	return v19
}
func F_wolfSSL_get_shared_ciphers(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	v4 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	if l0 == v4 {
		v39 = v4
	} else {
		if l2 <= int32(0) {
			v39 = v4
		} else {
			v15 = int32(0)
			if l0 == v15 {
				v22 = int32(0)
			} else {
				v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
				v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
				v21 = F_GetCipherNameIana(m, v19, v20)
				mBase = m.M
				v22 = v21
			}
			v23 = F_strlen(m, v22)
			mBase = m.M
			v25 = v23 + int32(1)
			if base.Ui32(v25) <= base.Ui32(l2) {
				v27 = int32(-1)
			} else {
				v27 = v15
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v27
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
			v35 = v29&v25 | l2&(v31^int32(-1))
			if v35 != 0 {
				base.MemoryCopy(m, l1, v22, v35)
			} else {
			}
			v39 = l1
		}
	}
	m.G0 = v8 + int32(16)
	return v39
}
func F_wolfSSL_has_pending(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
		return base.B2i32(v6 != int32(0))
	}
}
func F_wolfSSL_set_fd(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	if l0 == int32(0) {
		return int32(-173)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 456, 4))) = l1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4))) = l1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = l0 + int32(452)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = l0 + int32(456)
		return int32(1)
	}
}
func F_wolfSSL_set_min_proto_version(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	v3 = int32(0)
	if l0 == v3 {
		v111 = v3
		return v111
	} else {
		switch l1 - int32(768) {
		case 0, 1:
			v16 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 829, 1))) = uint8(v16)
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
			if l1 != int32(768) {
				v31 = v18
				v33 = v31 | int32(4096)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4))) = v33
				v35 = v33
			} else {
				v35 = v18
			}
			v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
			v39 = int32(738205696)
			return base.B2i32(v36 == int32(3)) & base.B2i32(v35&v39 != v39)
		case 2:
			v8 = int32(2)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 829, 1))) = uint8(v8)
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
			v27 = v10
			v31 = v27 | int32(8192)
			v33 = v31 | int32(4096)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4))) = v33
			v35 = v33
			v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
			v39 = int32(738205696)
			return base.B2i32(v36 == int32(3)) & base.B2i32(v35&v39 != v39)
		case 3:
			v21 = int32(3)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 829, 1))) = uint8(v21)
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
			v24 = v23
			v27 = v24 | int32(67108864)
			v31 = v27 | int32(8192)
			v33 = v31 | int32(4096)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4))) = v33
			v35 = v33
			v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
			v39 = int32(738205696)
			return base.B2i32(v36 == int32(3)) & base.B2i32(v35&v39 != v39)
		case 4:
			v11 = int32(4)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 829, 1))) = uint8(v11)
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
			v24 = v13 | int32(134217728)
			v27 = v24 | int32(67108864)
			v31 = v27 | int32(8192)
			v33 = v31 | int32(4096)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4))) = v33
			v35 = v33
			v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
			v39 = int32(738205696)
			return base.B2i32(v36 == int32(3)) & base.B2i32(v35&v39 != v39)
		default:
			if l1 != 0 {
				v111 = v3
			} else {
				v45 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 829, 1))) = uint8(v45)
				v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
				if v48 == int32(3) {
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
					v52 = int32(738205696)
					if v51&v52 != v52 {
						v111 = v45
					} else {
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4))) = v56 | int32(4096)
						v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
						v63 = int32(738205696)
						if base.B2i32(v60 == int32(3))&base.B2i32(v56&v63 != v63) != 0 {
							v111 = v45
						} else {
							v68 = int32(2)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 829, 1))) = uint8(v68)
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
							v72 = v70 | int32(12288)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4))) = v72
							v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
							v77 = int32(738205696)
							if base.B2i32(v74 == int32(3))&base.B2i32(v72&v77 != v77) != 0 {
								v111 = v45
							} else {
								v82 = int32(3)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 829, 1))) = uint8(v82)
								v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
								v86 = v84 | int32(67121152)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4))) = v86
								v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
								v91 = int32(738205696)
								if base.B2i32(v88 == v82)&base.B2i32(v86&v91 != v91) != 0 {
									v111 = v45
								} else {
									v96 = int32(4)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 829, 1))) = uint8(v96)
									v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
									v100 = v98 | int32(201338880)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4))) = v100
									v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
									v105 = int32(738205696)
									v111 = base.B2i32(v102 == int32(3)) & base.B2i32(v100&v105 != v105)
								}
							}
						}
					}
				} else {
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4))) = v56 | int32(4096)
					v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
					v63 = int32(738205696)
					if base.B2i32(v60 == int32(3))&base.B2i32(v56&v63 != v63) != 0 {
						v111 = v45
					} else {
						v68 = int32(2)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 829, 1))) = uint8(v68)
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
						v72 = v70 | int32(12288)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4))) = v72
						v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
						v77 = int32(738205696)
						if base.B2i32(v74 == int32(3))&base.B2i32(v72&v77 != v77) != 0 {
							v111 = v45
						} else {
							v82 = int32(3)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 829, 1))) = uint8(v82)
							v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
							v86 = v84 | int32(67121152)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4))) = v86
							v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
							v91 = int32(738205696)
							if base.B2i32(v88 == v82)&base.B2i32(v86&v91 != v91) != 0 {
								v111 = v45
							} else {
								v96 = int32(4)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 829, 1))) = uint8(v96)
								v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
								v100 = v98 | int32(201338880)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4))) = v100
								v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
								v105 = int32(738205696)
								v111 = base.B2i32(v102 == int32(3)) & base.B2i32(v100&v105 != v105)
							}
						}
					}
				}
			}
			return v111
		}
	}
}
func F_wolfSSL_set_write_fd(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	if l0 == int32(0) {
		return int32(-173)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 456, 4))) = l1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = l0 + int32(456)
		return int32(1)
	}
}
func F_wolfSSL_write_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	v5 = int32(0)
	if l3 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(0)
	} else {
	}
	if l0 == int32(0) {
		v44 = v5
		return v44
	} else {
		if l1 == int32(0) {
			v44 = v5
			return v44
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 884, 4)))
			if v13 != 0 {
				m.T0[v13].(func(*base.Module, int32, int32, int32))(m, l0, int32(8), int32(1))
				mBase = m.M
				v19 = m.ExcPending
				if v19 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 888, 4))) = int32(8)
					v22 = int32(0)
					v23 = F_SendData(m, l0, l1, l2)
					mBase = m.M
					v24 = m.ExcPending
					if v24 != 0 {
						return int32(0)
					} else {
						if v23 < int32(0) {
							v44 = v22
						} else {
							v29 = v23 | v23>>(uint(int32(31))%32)
							if l3 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v29
							} else {
							}
							if v23 == int32(0) {
								v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 1))))
								if v33&int32(128) != 0 {
									v44 = v22
								} else {
									if base.Ui32(v29) < base.Ui32(l2) {
										v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 1))))
										if v37&int32(128) == int32(0) {
											v44 = v22
										} else {
											v44 = int32(1)
										}
									} else {
										v44 = int32(1)
									}
								}
							} else {
								if base.Ui32(v29) < base.Ui32(l2) {
									v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 1))))
									if v37&int32(128) == int32(0) {
										v44 = v22
									} else {
										v44 = int32(1)
									}
								} else {
									v44 = int32(1)
								}
							}
						}
						return v44
					}
				}
			} else {
				v22 = int32(0)
				v23 = F_SendData(m, l0, l1, l2)
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return int32(0)
				} else {
					if v23 < int32(0) {
						v44 = v22
					} else {
						v29 = v23 | v23>>(uint(int32(31))%32)
						if l3 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v29
						} else {
						}
						if v23 == int32(0) {
							v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 1))))
							if v33&int32(128) != 0 {
								v44 = v22
							} else {
								if base.Ui32(v29) < base.Ui32(l2) {
									v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 1))))
									if v37&int32(128) == int32(0) {
										v44 = v22
									} else {
										v44 = int32(1)
									}
								} else {
									v44 = int32(1)
								}
							}
						} else {
							if base.Ui32(v29) < base.Ui32(l2) {
								v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 1))))
								if v37&int32(128) == int32(0) {
									v44 = v22
								} else {
									v44 = int32(1)
								}
							} else {
								v44 = int32(1)
							}
						}
					}
					return v44
				}
			}
		}
	}
}
func F_wolfssl_local_GetMaxPlaintextSize(m *base.Module, l0 int32) int32 {
	var v4 int32
	_ = v4
	if l0 != 0 {
		v4 = int32(16384)
	} else {
		v4 = int32(-173)
	}
	return v4
}
func F_wolfssl_make_rng(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	if l0 == int32(0) {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
		if v14 != 0 {
			return int32(18995684)
		} else {
			v21 = F___pthread_mutex_lock(m, int32(18995844))
			mBase = m.M
			if v21 != 0 {
				v22 = int32(-106)
			} else {
				v22 = int32(0)
			}
			if v22 == int32(0) {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
				if v26 != 0 {
					v36 = F___pthread_mutex_unlock(m, int32(18995844))
					mBase = m.M
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
					if v41 != 0 {
						v42 = int32(18995684)
					} else {
						v42 = int32(0)
					}
					return v42
				} else {
					v28 = F_wc_InitRng(m, int32(18995684))
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						return int32(0)
					} else {
						if v28 != 0 {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4))) = int32(1)
						}
						v36 = F___pthread_mutex_unlock(m, int32(18995844))
						mBase = m.M
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
						if v41 != 0 {
							v42 = int32(18995684)
						} else {
							v42 = int32(0)
						}
						return v42
					}
				}
			} else {
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
				if v41 != 0 {
					v42 = int32(18995684)
				} else {
					v42 = int32(0)
				}
				return v42
			}
		}
	} else {
		v5 = F_wc_InitRng(m, l0)
		mBase = m.M
		v8 = m.ExcPending
		if v8 != 0 {
			return int32(0)
		} else {
			if v5 != 0 {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
				if v14 != 0 {
					return int32(18995684)
				} else {
					v21 = F___pthread_mutex_lock(m, int32(18995844))
					mBase = m.M
					if v21 != 0 {
						v22 = int32(-106)
					} else {
						v22 = int32(0)
					}
					if v22 == int32(0) {
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
						if v26 != 0 {
							v36 = F___pthread_mutex_unlock(m, int32(18995844))
							mBase = m.M
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
							if v41 != 0 {
								v42 = int32(18995684)
							} else {
								v42 = int32(0)
							}
							return v42
						} else {
							v28 = F_wc_InitRng(m, int32(18995684))
							mBase = m.M
							v29 = m.ExcPending
							if v29 != 0 {
								return int32(0)
							} else {
								if v28 != 0 {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4))) = int32(1)
								}
								v36 = F___pthread_mutex_unlock(m, int32(18995844))
								mBase = m.M
								v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
								if v41 != 0 {
									v42 = int32(18995684)
								} else {
									v42 = int32(0)
								}
								return v42
							}
						}
					} else {
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
						if v41 != 0 {
							v42 = int32(18995684)
						} else {
							v42 = int32(0)
						}
						return v42
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(1)
				return l0
			}
		}
	}
}
