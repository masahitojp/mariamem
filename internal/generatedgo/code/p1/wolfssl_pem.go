package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_PEM_do_header(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v33, v33__h uint64
	_, _ = v33, v33__h
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59, v59__h uint64
	_, _ = v59, v59__h
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	v6 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(80)
	m.G0 = v10
	if l0 == v6 {
		v127 = v6
		m.G0 = v10 + int32(80)
		return v127
	} else {
		if l1 == int32(0) {
			v127 = v6
			m.G0 = v10 + int32(80)
			return v127
		} else {
			if l2 == int32(0) {
				v127 = v6
				m.G0 = v10 + int32(80)
				return v127
			} else {
				if l3 == int32(0) {
					v127 = v6
					m.G0 = v10 + int32(80)
					return v127
				} else {
					v22 = m.T0[l3].(func(*base.Module, int32, int32, int32, int32) int32)(m, v10, int32(80), int32(0), l4)
					mBase = m.M
					v25 = m.ExcPending
					if v25 != 0 {
						return int32(0)
					} else {
						if v22 < int32(0) {
							v127 = v6
						} else {
							v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							v33, v33__h = 0x0, 0x0
							v35 = m.G0
							v37 = v35 - int32(32)
							m.G0 = v37
							v39 = int32(-173)
							if l0 == int32(0) {
								v94 = v39
							} else {
								if l1 == int32(0) {
									v94 = v39
								} else {
									if v10 == int32(0) {
										v94 = v39
									} else {
										v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
										if v46 == int32(0) {
											v94 = v39
										} else {
											v49 = int32(-132)
											v51 = l0 + int32(104)
											v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
											v54 = l0 + int32(20)
											v55 = F_Base16_Decode(m, v51, v52, v51, v54)
											mBase = m.M
											if v55 != 0 {
												v94 = v49
											} else {
												v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
												if base.Ui32(v56) < base.Ui32(int32(8)) {
													v94 = v49
												} else {
													v59, v59__h = 0x0, 0x0
													base.Simd_p_v128_store(m, v37, int32(16), v59, v59__h)
													base.Simd_p_v128_store(m, v37, int32(0), v33, v33__h)
													v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
													v67 = F_wc_PBKDF1(m, v37, v10, v22, v51, int32(8), int32(1), v66, int32(3))
													mBase = m.M
													if v67 != 0 {
														v94 = v67
													} else {
														v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
														if v69 == int32(8) {
															v72 = F_wc_Des_CbcDecryptWithKey(m, l1, l1, v28, v37, v51)
															mBase = m.M
															v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
															v74 = v73
															v75 = v72
														} else {
															v74 = v69
															v75 = int32(0)
														}
														if v74 == int32(7) {
															v78 = F_wc_Des3_CbcDecryptWithKey(m, l1, l1, v28, v37, v51)
															mBase = m.M
															v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
															v80 = v78
															v81 = v79
														} else {
															v80 = v75
															v81 = v74
														}
														if v81 == int32(2) {
															v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
															v85 = F_wc_AesCbcDecryptWithKey(m, l1, l1, v28, v37, v84, v51)
															mBase = m.M
															v86 = v85
														} else {
															v86 = v80
														}
														v87 = base.AtomicFence(m)
														base.Simd_p_v128_store(m, v37, int32(16), v33, v33__h)
														base.Simd_p_v128_store(m, v37, int32(0), v33, v33__h)
														v92 = base.AtomicFence(m)
														v94 = v86
													}
												}
											}
										}
									}
								}
							}
							m.G0 = v37 + int32(32)
							v100 = int32(0)
							v101 = base.B2i32(v94 == v100)
							if v22 == v100 {
								v127 = v101
							} else {
								v104 = base.AtomicFence(m)
								if base.Ui32(int32(4)) <= base.Ui32(v22) {
									v108 = v22 & int32(2147483644)
									if v108 != 0 {
										base.MemoryFill(m, v10, int32(0), v108)
									} else {
									}
									v112 = v22 & int32(3)
									if v112 == int32(0) {
									} else {
										v116 = v108 + v10
										v117 = v112
										if v117 == int32(0) {
										} else {
											base.MemoryFill(m, v116, int32(0), v117)
										}
									}
								} else {
									v116 = v10
									v117 = v22
									if v117 == int32(0) {
									} else {
										base.MemoryFill(m, v116, int32(0), v117)
									}
								}
								v124 = base.AtomicFence(m)
								v127 = v101
							}
						}
						m.G0 = v10 + int32(80)
						return v127
					}
				}
			}
		}
	}
}
func F_wolfSSL_PEM_write_bio_X509_AUX(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	v3 = int32(0)
	if l0 == v3 {
		v48 = v3
		return v48
	} else {
		if l1 == int32(0) {
			v48 = v3
			return v48
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4)))
			if v11 == int32(0) {
				v48 = v3
				return v48
			} else {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
				if v14 == int32(0) {
					v48 = v3
					return v48
				} else {
					v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
					v18 = int32(0)
					v22 = F_wc_DerToPemEx(m, v14, v17, v18, v18, v18, v18)
					mBase = m.M
					if v22 < v18 {
						v48 = v3
						return v48
					} else {
						v25 = F_wolfSSL_Malloc(m, v22)
						mBase = m.M
						v28 = m.ExcPending
						if v28 != 0 {
							return int32(0)
						} else {
							if v25 == int32(0) {
								v48 = v3
								return v48
							} else {
								v31 = int32(0)
								v33 = F_wc_DerToPemEx(m, v14, v17, v25, v22, v31, v31)
								mBase = m.M
								if v33 < v31 {
									F_wolfSSL_Free(m, v25)
									mBase = m.M
									v37 = m.ExcPending
									if v37 != 0 {
										return int32(0)
									} else {
										return int32(0)
									}
								} else {
									v40 = F_wolfSSL_BIO_write(m, l0, v25, v22)
									mBase = m.M
									v41 = m.ExcPending
									if v41 != 0 {
										return int32(0)
									} else {
										F_wolfSSL_Free(m, v25)
										mBase = m.M
										v43 = m.ExcPending
										if v43 != 0 {
											return int32(0)
										} else {
											v48 = base.B2i32(int32(0) < v40)
											return v48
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
func F_wolfssl_pem_write_rsa_public_key(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v4
	if l1 != 0 {
		v14 = l0
	} else {
		v14 = v4
	}
	if v14 != 0 {
		v18 = F_wolfSSL_RSA_To_Der_ex(m, l1, v9+int32(12), int32(1))
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			if int32(0) <= v18 {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
				if v24 == int32(0) {
					v37 = v4
					v40 = v37
					m.G0 = v9 + int32(16)
					return v40
				} else {
					v27 = F_der_write_to_file_as_pem(m, v24, v18, l0, l2)
					mBase = m.M
					v28 = m.ExcPending
					if v28 != 0 {
						return int32(0)
					} else {
						v32 = v24
						v33 = v27
						F_wolfSSL_Free(m, v32)
						mBase = m.M
						v35 = m.ExcPending
						if v35 != 0 {
							return int32(0)
						} else {
							v37 = v33
							v40 = v37
							m.G0 = v9 + int32(16)
							return v40
						}
					}
				}
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
				if v29 == int32(0) {
					v37 = v4
					v40 = v37
					m.G0 = v9 + int32(16)
					return v40
				} else {
					v32 = v29
					v33 = v4
					F_wolfSSL_Free(m, v32)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return int32(0)
					} else {
						v37 = v33
						v40 = v37
						m.G0 = v9 + int32(16)
						return v40
					}
				}
			}
		}
	} else {
		v40 = v4
		m.G0 = v9 + int32(16)
		return v40
	}
}
