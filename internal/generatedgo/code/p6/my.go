package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_aes_crypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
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
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	v13 = m.G0
	v15 = v13 - int32(1056)
	m.G0 = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1052, 4))) = int32(0)
	if l0 == int32(2) {
		v21 = int32(15918372)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v21
		v24 = F_wolfSSL_EVP_CIPHER_CTX_new(m)
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v24
			v42 = v21
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0<<(uint(int32(2))%32))), 18520396, 4)))
			v47 = m.T0[v46].(func(*base.Module, int32) int32)(m, l7)
			mBase = m.M
			v48 = m.ExcPending
			if v48 != 0 {
				return int32(0)
			} else {
				v51 = m.T0[v43].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, v15, v47, l1&int32(1), l6, l7, l8, l9)
				mBase = m.M
				v52 = m.ExcPending
				if v52 != 0 {
					return int32(0)
				} else {
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
					if v51 != 0 {
						F_wolfSSL_EVP_CIPHER_CTX_free(m, v53)
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
							return int32(0)
						} else {
							v91 = v51
							m.G0 = v15 + int32(1056)
							return v91
						}
					} else {
						v56 = int32(-101)
						if v53 == int32(0) {
							v77 = int32(-101)
							v78 = v56
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
							v81 = m.T0[v80].(func(*base.Module, int32) int32)(m, v15)
							mBase = m.M
							v82 = m.ExcPending
							if v82 != 0 {
								return int32(0)
							} else {
								if v77|v78 == int32(0) {
									v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1048, 4)))
									v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1052, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v86 + v87
								} else {
								}
								if v77 != 0 {
									v90 = v77
								} else {
									v90 = v78
								}
								v91 = v90
								m.G0 = v15 + int32(1056)
								return v91
							}
						} else {
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 12, 4)))
							v64 = m.T0[v63].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v15, l2, l3, l4, v15+int32(1052))
							mBase = m.M
							v65 = m.ExcPending
							if v65 != 0 {
								return int32(0)
							} else {
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
								if v66 == int32(0) {
									v77 = v64
									v78 = v56
									v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
									v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
									v81 = m.T0[v80].(func(*base.Module, int32) int32)(m, v15)
									mBase = m.M
									v82 = m.ExcPending
									if v82 != 0 {
										return int32(0)
									} else {
										if v77|v78 == int32(0) {
											v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1048, 4)))
											v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1052, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v86 + v87
										} else {
										}
										if v77 != 0 {
											v90 = v77
										} else {
											v90 = v78
										}
										v91 = v90
										m.G0 = v15 + int32(1056)
										return v91
									}
								} else {
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1052, 4)))
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 16, 4)))
									v75 = m.T0[v74].(func(*base.Module, int32, int32, int32) int32)(m, v15, l4+v69, v15+int32(1048))
									mBase = m.M
									v76 = m.ExcPending
									if v76 != 0 {
										return int32(0)
									} else {
										v77 = v64
										v78 = v75
										v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
										v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
										v81 = m.T0[v80].(func(*base.Module, int32) int32)(m, v15)
										mBase = m.M
										v82 = m.ExcPending
										if v82 != 0 {
											return int32(0)
										} else {
											if v77|v78 == int32(0) {
												v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1048, 4)))
												v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1052, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v86 + v87
											} else {
											}
											if v77 != 0 {
												v90 = v77
											} else {
												v90 = v78
											}
											v91 = v90
											m.G0 = v15 + int32(1056)
											return v91
										}
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		v29 = int32(15918372)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v29
		v32 = F_wolfSSL_EVP_CIPHER_CTX_new(m)
		mBase = m.M
		v33 = m.ExcPending
		if v33 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v32
			if l1&int32(2) == int32(0) {
				v42 = v29
			} else {
				v39 = int32(15918416)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v39
				v42 = v39
			}
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0<<(uint(int32(2))%32))), 18520396, 4)))
			v47 = m.T0[v46].(func(*base.Module, int32) int32)(m, l7)
			mBase = m.M
			v48 = m.ExcPending
			if v48 != 0 {
				return int32(0)
			} else {
				v51 = m.T0[v43].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, v15, v47, l1&int32(1), l6, l7, l8, l9)
				mBase = m.M
				v52 = m.ExcPending
				if v52 != 0 {
					return int32(0)
				} else {
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
					if v51 != 0 {
						F_wolfSSL_EVP_CIPHER_CTX_free(m, v53)
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
							return int32(0)
						} else {
							v91 = v51
							m.G0 = v15 + int32(1056)
							return v91
						}
					} else {
						v56 = int32(-101)
						if v53 == int32(0) {
							v77 = int32(-101)
							v78 = v56
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
							v81 = m.T0[v80].(func(*base.Module, int32) int32)(m, v15)
							mBase = m.M
							v82 = m.ExcPending
							if v82 != 0 {
								return int32(0)
							} else {
								if v77|v78 == int32(0) {
									v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1048, 4)))
									v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1052, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v86 + v87
								} else {
								}
								if v77 != 0 {
									v90 = v77
								} else {
									v90 = v78
								}
								v91 = v90
								m.G0 = v15 + int32(1056)
								return v91
							}
						} else {
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 12, 4)))
							v64 = m.T0[v63].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v15, l2, l3, l4, v15+int32(1052))
							mBase = m.M
							v65 = m.ExcPending
							if v65 != 0 {
								return int32(0)
							} else {
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
								if v66 == int32(0) {
									v77 = v64
									v78 = v56
									v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
									v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
									v81 = m.T0[v80].(func(*base.Module, int32) int32)(m, v15)
									mBase = m.M
									v82 = m.ExcPending
									if v82 != 0 {
										return int32(0)
									} else {
										if v77|v78 == int32(0) {
											v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1048, 4)))
											v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1052, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v86 + v87
										} else {
										}
										if v77 != 0 {
											v90 = v77
										} else {
											v90 = v78
										}
										v91 = v90
										m.G0 = v15 + int32(1056)
										return v91
									}
								} else {
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1052, 4)))
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 16, 4)))
									v75 = m.T0[v74].(func(*base.Module, int32, int32, int32) int32)(m, v15, l4+v69, v15+int32(1048))
									mBase = m.M
									v76 = m.ExcPending
									if v76 != 0 {
										return int32(0)
									} else {
										v77 = v64
										v78 = v75
										v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
										v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
										v81 = m.T0[v80].(func(*base.Module, int32) int32)(m, v15)
										mBase = m.M
										v82 = m.ExcPending
										if v82 != 0 {
											return int32(0)
										} else {
											if v77|v78 == int32(0) {
												v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1048, 4)))
												v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1052, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v86 + v87
											} else {
											}
											if v77 != 0 {
												v90 = v77
											} else {
												v90 = v78
											}
											v91 = v90
											m.G0 = v15 + int32(1056)
											return v91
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
func F_my_base64_needed_decoded_length(m *base.Module, l0 int32) int32 {
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	v2 = int32(3)
	v5 = base.I32_div_s(l0+v2, int32(4))
	return v5 * v2
}
func F_my_base64_needed_encoded_length(m *base.Module, l0 int32) int32 {
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v2 = int32(2)
	v5 = base.I32_div_s(l0+v2, int32(3))
	v7 = v5 << (uint(v2) % 32)
	v8 = int32(1)
	v11 = base.I32_div_s(v7-v8, int32(76))
	return v11 + v7 + v8
}
func F_my_charset_loader_init_mysys(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v15 int32
	_ = v15
	v2 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = int32(663)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = int32(664)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(665)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(666)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = int32(667)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519680, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = v15
	return
}
func F_my_chsize(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int64
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v35 int64
	_ = v35
	var v39 int64
	_ = v39
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int64
	_ = v52
	var v56 int64
	_ = v56
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	v5 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(4112)
	m.G0 = v10
	v15 = F_my_seek(m, l0, int64(0), int32(2), int32(24))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v10 + int32(4112)
	return v97
L2:
	;
	return int32(0)
L3:
	;
	if l1 == v15 {
		v97 = v5
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if base.Ui64(l1) < base.Ui64(v15) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v77 = int32(1)
	if l3&int32(16) == int32(0) {
		v97 = v77
		goto L1
	} else {
		goto L21
	}
L6:
	;
	v21 = F___wrap_ftruncate(m, l0, l1)
	mBase = m.M
	if v21 == int32(0) {
		v97 = v5
		goto L1
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	base.MemoryFill(m, v10+int32(16), l2, int32(4096))
	v35 = l1 - v15
	if base.Ui64(int64(4097)) <= base.Ui64(v35) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v24 = m.G1
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v26 = m.G1
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(368))), 0, 4)))
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v25
	goto L5
L11:
	;
	v39 = v35
	goto L14
L12:
	;
	v56 = v35
	goto L13
L13:
	;
	v66 = F_my_write(m, l0, v10+int32(16), base.I32_wrap_i64(v56), int32(4))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L2
	} else {
		goto L19
	}
L14:
	;
	v49 = F_my_write(m, l0, v10+int32(16), int32(4096), int32(4))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L2
	} else {
		goto L16
	}
L15:
	;
	v56 = v52
	goto L13
L16:
	;
	if v49 != 0 {
		goto L5
	} else {
		goto L17
	}
L17:
	;
	v52 = v39 - int64(4096)
	if base.Ui64(int64(4097)) <= base.Ui64(v52) {
		v39 = v52
		goto L14
	} else {
		goto L18
	}
L18:
	;
	goto L15
L19:
	;
	if v66 == int32(0) {
		v97 = v5
		goto L1
	} else {
		goto L20
	}
L20:
	;
	goto L5
L21:
	;
	v82 = m.G1
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(368))), 0, 4)))
	goto L22
L22:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v86
	F_my_error(m, int32(14), int32(4), v10)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L2
	} else {
		goto L23
	}
L23:
	;
	v97 = v77
	goto L1
}
func F_my_convert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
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
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v120 int32
	_ = v120
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v219 int32
	_ = v219
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v329 int32
	_ = v329
	var v345 int32
	_ = v345
	var v349 int32
	_ = v349
	var v361 int32
	_ = v361
	var v390 int32
	_ = v390
	v17 = m.G0
	v19 = v17 - int32(16)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 12, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if (v21|v22)&int32(8192) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v19 + int32(16)
	return v390
L2:
	;
	v26 = l0 + l1
	v27 = l3 + l4
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 104, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 24, 4)))
	v35 = l3
	v39 = l0
	v43 = int32(0)
	goto L5
L3:
	;
	goto L4
L4:
	;
	if base.Ui32(l1) < base.Ui32(l4) {
		goto L34
	} else {
		goto L35
	}
L5:
	;
	v50 = m.T0[v29].(func(*base.Module, int32, int32, int32, int32) int32)(m, l5, v19+int32(8), v35, v27)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	v35 = v74
	v39 = v39 + v135
	v43 = v138
	goto L5
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v120
	v390 = v39 - l0
	goto L1
L9:
	;
	v77 = m.T0[v31].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, v75, v39, v26)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L10
	} else {
		goto L23
	}
L10:
	;
	return int32(0)
L11:
	;
	if int32(0) < v50 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
	v74 = v35 + v50
	v75 = v57
	v76 = v43
	goto L9
L13:
	;
	goto L14
L14:
	;
	if v50 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v74 = v71
	v75 = v70
	v76 = v43 + int32(1)
	goto L9
L16:
	;
	if base.Ui32(int32(-100)) <= base.Ui32(v50) {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	v65 = int32(63)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = v65
	v70 = v65
	v71 = v35 + int32(1)
	goto L15
L19:
	;
	v60 = int32(63)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = v60
	v70 = v60
	v71 = v35 - v50
	goto L15
L20:
	;
	goto L21
L21:
	;
	if base.Ui32(v27) <= base.Ui32(v35) {
		v120 = v43
		goto L8
	} else {
		goto L22
	}
L22:
	;
	goto L18
L23:
	;
	if int32(0) < v77 {
		v135 = v77
		v138 = v76
		goto L7
	} else {
		goto L24
	}
L24:
	;
	v89 = v77
	v92 = v76
	goto L25
L25:
	;
	if v89 != 0 {
		v120 = v92
		goto L8
	} else {
		goto L27
	}
L26:
	;
	v135 = v105
	v138 = v103
	goto L7
L27:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
	if v97 == int32(63) {
		v120 = v92
		goto L8
	} else {
		goto L28
	}
L28:
	;
	v100 = int32(63)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = v100
	v103 = v92 + int32(1)
	v105 = m.T0[v31].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, v100, v39, v26)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L10
	} else {
		goto L29
	}
L29:
	;
	if v105 <= int32(0) {
		v89 = v105
		v92 = v103
		goto L25
	} else {
		goto L30
	}
L30:
	;
	goto L26
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(0)
	v390 = v145
	goto L1
L32:
	;
	v219 = int32(0)
	goto L45
L33:
	;
	if v183 == int32(0) {
		goto L31
	} else {
		goto L44
	}
L34:
	;
	v145 = l1
	goto L36
L35:
	;
	v145 = l4
	goto L36
L36:
	;
	if base.Ui32(v145) < base.Ui32(int32(4)) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v176 = l0
	v179 = l3
	v183 = v145
	goto L33
L38:
	;
	goto L39
L39:
	;
	v148 = l0
	v151 = l3
	v155 = v145
	goto L40
L40:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
	if v164&int32(-2139062144) != 0 {
		v194 = v148
		v197 = v151
		v201 = v155
		goto L32
	} else {
		goto L42
	}
L41:
	;
	v176 = v169
	v179 = v171
	v183 = v173
	goto L33
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4))) = v164
	v168 = int32(4)
	v169 = v148 + v168
	v171 = v151 + v168
	v173 = v155 - v168
	if base.Ui32(int32(3)) < base.Ui32(v173) {
		v148 = v169
		v151 = v171
		v155 = v173
		goto L40
	} else {
		goto L43
	}
L43:
	;
	goto L41
L44:
	;
	v194 = v176
	v197 = v179
	v201 = v183
	goto L32
L45:
	;
	v227 = v194 + v219
	v228 = v197 + v219
	v229 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 1))))
	if v229 < int32(0) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	goto L31
L47:
	;
	v235 = v227 + (l1 + v201 - v145 - v219)
	v239 = v228 + (l4 + v201 - v145 - v219)
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 104, 4)))
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 20, 4)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 4)))
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 24, 4)))
	v254 = int32(0)
	v258 = v227
	v259 = v228
	goto L50
L48:
	;
	goto L49
L49:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 1))) = uint8(v229)
	v361 = v219 + int32(1)
	if v201 != v361 {
		v219 = v361
		goto L45
	} else {
		goto L75
	}
L50:
	;
	v265 = m.T0[v243].(func(*base.Module, int32, int32, int32, int32) int32)(m, l5, v19+int32(12), v259, v239)
	mBase = m.M
	v266 = m.ExcPending
	if v266 != 0 {
		goto L10
	} else {
		goto L55
	}
L52:
	;
	v254 = v349
	v258 = v345 + v258
	v259 = v289
	goto L50
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v329
	v390 = v145 - v201 + v219 - (v194 + v219) + v258
	goto L1
L54:
	;
	v290 = m.T0[v245].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, v287, v258, v235)
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L10
	} else {
		goto L67
	}
L55:
	;
	if int32(0) < v265 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	v287 = v270
	v288 = v254
	v289 = v265 + v259
	goto L54
L57:
	;
	goto L58
L58:
	;
	if v265 != 0 {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	v287 = v284
	v288 = v254 + int32(1)
	v289 = v283
	goto L54
L60:
	;
	if base.Ui32(int32(-100)) <= base.Ui32(v265) {
		goto L63
	} else {
		goto L64
	}
L61:
	;
	goto L62
L62:
	;
	v278 = int32(63)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v278
	v283 = v259 + int32(1)
	v284 = v278
	goto L59
L63:
	;
	v273 = int32(63)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v273
	v283 = v259 - v265
	v284 = v273
	goto L59
L64:
	;
	goto L65
L65:
	;
	if base.Ui32(v239) <= base.Ui32(v259) {
		v329 = v254
		goto L53
	} else {
		goto L66
	}
L66:
	;
	goto L62
L67:
	;
	if int32(0) < v290 {
		v345 = v290
		v349 = v288
		goto L52
	} else {
		goto L68
	}
L68:
	;
	v297 = v290
	v301 = v288
	goto L69
L69:
	;
	if v297 != 0 {
		v329 = v301
		goto L53
	} else {
		goto L71
	}
L70:
	;
	v345 = v318
	v349 = v316
	goto L52
L71:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	if v310 == int32(63) {
		v329 = v301
		goto L53
	} else {
		goto L72
	}
L72:
	;
	v313 = int32(63)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v313
	v316 = v301 + int32(1)
	v318 = m.T0[v245].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, v313, v258, v235)
	mBase = m.M
	v319 = m.ExcPending
	if v319 != 0 {
		goto L10
	} else {
		goto L73
	}
L73:
	;
	if v318 <= int32(0) {
		v297 = v318
		v301 = v316
		goto L69
	} else {
		goto L74
	}
L74:
	;
	goto L70
L75:
	;
	goto L46
}
func F_my_copy_fix_mb2_or_mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v13 = base.I32_rem_u_s(l4, v12)
	if v13 == int32(0) {
		v16 = F_my_copy_fix_mb(m, l0, l1, l2, l3, l4, l5, l6)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			return v16
		}
	} else {
		if l5 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4))) = l3
			return int32(0)
		} else {
			if base.Ui32(l2) < base.Ui32(v12) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4))) = l3
				return int32(0)
			} else {
				v24 = v12 - v13
				if v24 != 0 {
					base.MemoryFill(m, l1, int32(0), v24)
				} else {
				}
				if v13 != 0 {
					base.MemoryCopy(m, l1+v24, l3, v13)
				} else {
				}
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 88, 4)))
				v33 = m.T0[v32].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l1+v29)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v36 = base.B2i32(v33 == v35)
					if v33 == v35 {
						v52 = v33
						v59 = F_my_copy_fix_mb(m, l0, l1+v52, l2-v52, l3+v13, l4-v13, l5-int32(1), l6)
						mBase = m.M
						v60 = m.ExcPending
						if v60 != 0 {
							return int32(0)
						} else {
							if v36 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4))) = l3
							} else {
							}
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
							return v64 + v59
						}
					} else {
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 4)))
						v41 = m.T0[v40].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, int32(63), l1, l1+v35)
						mBase = m.M
						v42 = m.ExcPending
						if v42 != 0 {
							return int32(0)
						} else {
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
							if v41 == v43 {
								v52 = v41
								v59 = F_my_copy_fix_mb(m, l0, l1+v52, l2-v52, l3+v13, l4-v13, l5-int32(1), l6)
								mBase = m.M
								v60 = m.ExcPending
								if v60 != 0 {
									return int32(0)
								} else {
									if v36 == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4))) = l3
									} else {
									}
									v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
									return v64 + v59
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = l3
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4))) = l3
								return int32(0)
							}
						}
					}
				}
			}
		}
	}
}
func F_my_delete(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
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
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	if l1&int32(512) != 0 {
		v16 = F_my_open_parent_dir_nosymlinks(m, l0, v10+int32(12))
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			if v16 == int32(0) {
				v40 = int32(-1)
				v41 = int32(0)
				v45 = m.G1
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
				if v46 == int32(44) {
					v49 = l1 & int32(32)
				} else {
					v49 = v41
				}
				if v49 != 0 {
					v70 = v41
					m.G0 = v10 + int32(16)
					return v70
				} else {
					if v40 != 0 {
						v50 = m.G1
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(368))), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = v46
						if l1&int32(24) == int32(0) {
							v70 = v40
							m.G0 = v10 + int32(16)
							return v70
						} else {
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v59
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = l0
							F_my_error(m, int32(6), int32(4), v10)
							mBase = m.M
							v65 = m.ExcPending
							if v65 != 0 {
								return int32(0)
							} else {
								v70 = v40
								m.G0 = v10 + int32(16)
								return v70
							}
						}
					} else {
						if l1&int32(32768) == int32(0) {
							v70 = v41
						} else {
							v70 = v41
						}
						m.G0 = v10 + int32(16)
						return v70
					}
				}
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
				if v23 != int32(-2) {
					v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
					if v26 != int32(47) {
						v31 = F___wasilibc_nocwd___wasilibc_unlinkat(m, v23, v16)
						mBase = m.M
						v32 = v31
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
						if v33 < int32(0) {
							v40 = v32
						} else {
							v36 = F___wrap_close(m, v33)
							mBase = m.M
							v40 = v32
						}
						v41 = int32(0)
						v45 = m.G1
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
						if v46 == int32(44) {
							v49 = l1 & int32(32)
						} else {
							v49 = v41
						}
						if v49 != 0 {
							v70 = v41
							m.G0 = v10 + int32(16)
							return v70
						} else {
							if v40 != 0 {
								v50 = m.G1
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(368))), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = v46
								if l1&int32(24) == int32(0) {
									v70 = v40
									m.G0 = v10 + int32(16)
									return v70
								} else {
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v59
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = l0
									F_my_error(m, int32(6), int32(4), v10)
									mBase = m.M
									v65 = m.ExcPending
									if v65 != 0 {
										return int32(0)
									} else {
										v70 = v40
										m.G0 = v10 + int32(16)
										return v70
									}
								}
							} else {
								if l1&int32(32768) == int32(0) {
									v70 = v41
								} else {
									v70 = v41
								}
								m.G0 = v10 + int32(16)
								return v70
							}
						}
					} else {
						v29 = F_unlink(m, v16)
						mBase = m.M
						v30 = m.ExcPending
						if v30 != 0 {
							return int32(0)
						} else {
							v32 = v29
							v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
							if v33 < int32(0) {
								v40 = v32
							} else {
								v36 = F___wrap_close(m, v33)
								mBase = m.M
								v40 = v32
							}
							v41 = int32(0)
							v45 = m.G1
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
							if v46 == int32(44) {
								v49 = l1 & int32(32)
							} else {
								v49 = v41
							}
							if v49 != 0 {
								v70 = v41
								m.G0 = v10 + int32(16)
								return v70
							} else {
								if v40 != 0 {
									v50 = m.G1
									v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(368))), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = v46
									if l1&int32(24) == int32(0) {
										v70 = v40
										m.G0 = v10 + int32(16)
										return v70
									} else {
										v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v59
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = l0
										F_my_error(m, int32(6), int32(4), v10)
										mBase = m.M
										v65 = m.ExcPending
										if v65 != 0 {
											return int32(0)
										} else {
											v70 = v40
											m.G0 = v10 + int32(16)
											return v70
										}
									}
								} else {
									if l1&int32(32768) == int32(0) {
										v70 = v41
									} else {
										v70 = v41
									}
									m.G0 = v10 + int32(16)
									return v70
								}
							}
						}
					}
				} else {
					v29 = F_unlink(m, v16)
					mBase = m.M
					v30 = m.ExcPending
					if v30 != 0 {
						return int32(0)
					} else {
						v32 = v29
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
						if v33 < int32(0) {
							v40 = v32
						} else {
							v36 = F___wrap_close(m, v33)
							mBase = m.M
							v40 = v32
						}
						v41 = int32(0)
						v45 = m.G1
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
						if v46 == int32(44) {
							v49 = l1 & int32(32)
						} else {
							v49 = v41
						}
						if v49 != 0 {
							v70 = v41
							m.G0 = v10 + int32(16)
							return v70
						} else {
							if v40 != 0 {
								v50 = m.G1
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(368))), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = v46
								if l1&int32(24) == int32(0) {
									v70 = v40
									m.G0 = v10 + int32(16)
									return v70
								} else {
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v59
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = l0
									F_my_error(m, int32(6), int32(4), v10)
									mBase = m.M
									v65 = m.ExcPending
									if v65 != 0 {
										return int32(0)
									} else {
										v70 = v40
										m.G0 = v10 + int32(16)
										return v70
									}
								}
							} else {
								if l1&int32(32768) == int32(0) {
									v70 = v41
								} else {
									v70 = v41
								}
								m.G0 = v10 + int32(16)
								return v70
							}
						}
					}
				}
			}
		}
	} else {
		v37 = F_unlink(m, l0)
		mBase = m.M
		v38 = m.ExcPending
		if v38 != 0 {
			return int32(0)
		} else {
			v40 = v37
			v41 = int32(0)
			v45 = m.G1
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
			if v46 == int32(44) {
				v49 = l1 & int32(32)
			} else {
				v49 = v41
			}
			if v49 != 0 {
				v70 = v41
				m.G0 = v10 + int32(16)
				return v70
			} else {
				if v40 != 0 {
					v50 = m.G1
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(368))), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = v46
					if l1&int32(24) == int32(0) {
						v70 = v40
						m.G0 = v10 + int32(16)
						return v70
					} else {
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v59
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = l0
						F_my_error(m, int32(6), int32(4), v10)
						mBase = m.M
						v65 = m.ExcPending
						if v65 != 0 {
							return int32(0)
						} else {
							v70 = v40
							m.G0 = v10 + int32(16)
							return v70
						}
					}
				} else {
					if l1&int32(32768) == int32(0) {
						v70 = v41
					} else {
						v70 = v41
					}
					m.G0 = v10 + int32(16)
					return v70
				}
			}
		}
	}
}
func F_my_fopen(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v12 = l1 & int32(335544320)
	if v12 != 0 {
		if v12 == int32(268435456) {
			if l1&int32(1) != 0 {
				v19 = int32(97)
			} else {
				v19 = int32(119)
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 22, 1))) = uint8(v19)
			v41 = v9 + int32(23)
		} else {
			v23 = int32(43)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 23, 1))) = uint8(v23)
			if l1&int32(1) != 0 {
				v30 = int32(97)
			} else {
				v30 = int32(114)
			}
			if l1&int32(36864) != 0 {
				v33 = int32(119)
			} else {
				v33 = v30
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 22, 1))) = uint8(v33)
			v41 = v9 + int32(24)
		}
	} else {
		v37 = int32(114)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 22, 1))) = uint8(v37)
		v41 = v9 + int32(23)
	}
	v42 = int32(101)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 2))) = uint16(v42)
	v46 = F_fopen(m, l0, v9+int32(22))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		return int32(0)
	} else {
		if v46 != 0 {
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 72, 4)))
			if v52 < int32(0) {
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 56, 4)))
				v61 = v55
			} else {
				v56 = F___lockfile(m, v46)
				mBase = m.M
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 56, 4)))
				if v56 == int32(0) {
					v61 = v57
				} else {
					F___unlockfile(m, v46)
					mBase = m.M
					v61 = v57
				}
			}
			if v61 < int32(0) {
				v65 = m.G1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = int32(8)
				v69 = int32(-1)
			} else {
				v69 = v61
			}
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126864, 0, 4)))
			if base.Ui32(v71) <= base.Ui32(v69) {
				v73 = int32(18892800)
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18892800, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18892800, 0, 4))) = v75 + int32(1)
				m.G0 = v9 + int32(32)
				return v46
			} else {
				v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893432, 0, 4)))
				v81 = F_my_strdup(m, l0, l2)
				mBase = m.M
				v82 = m.ExcPending
				if v82 != 0 {
					return int32(0)
				} else {
					v83 = int32(3)
					v84 = v69 << (uint(v83) % 32)
					v85 = int32(18126868)
					v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126868, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+v86)), 0, 4))) = v81
					v89 = int32(18892800)
					v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18892800, 0, 4)))
					v92 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18892800, 0, 4))) = v91 + v92
					v95 = int32(18892808)
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18892808, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18892808, 0, 4))) = v97 + v92
					v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126868, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v84)), 4, 4))) = v83
					m.G0 = v9 + int32(32)
					return v46
				}
			}
		} else {
			v106 = m.G1
			v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
			v108 = m.G1
			v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(368))), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4))) = v107
			if l2&int32(25) == int32(0) {
				m.G0 = v9 + int32(32)
				return v46
			} else {
				v117 = m.G1
				v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+int32(368))), 0, 4)))
				v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v121
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = l0
				if l1&int32(67108864) != 0 {
					v128 = int32(29)
				} else {
					v128 = int32(1)
				}
				F_my_error(m, v128, int32(4), v9)
				mBase = m.M
				v131 = m.ExcPending
				if v131 != 0 {
					return int32(0)
				} else {
					m.G0 = v9 + int32(32)
					return v46
				}
			}
		}
	}
}
func F_my_gcvt(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v58 int64
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v105 int32
	_ = v105
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v168 int64
	_ = v168
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v250 int32
	_ = v250
	var v258 int32
	_ = v258
	var v262 int32
	_ = v262
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v322 int32
	_ = v322
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v347 int32
	_ = v347
	var v351 int32
	_ = v351
	var v354 int64
	_ = v354
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	var v396 int32
	_ = v396
	var v400 int32
	_ = v400
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v416 int32
	_ = v416
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v429 int32
	_ = v429
	var v435 int32
	_ = v435
	var v439 int32
	_ = v439
	var v445 int32
	_ = v445
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v483 int32
	_ = v483
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v510 int32
	_ = v510
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v523 int32
	_ = v523
	var v527 int32
	_ = v527
	var v541 int32
	_ = v541
	var v545 int32
	_ = v545
	var v548 int64
	_ = v548
	var v550 int32
	_ = v550
	var v558 int32
	_ = v558
	v13 = m.G0
	v15 = v13 - int32(1856)
	m.G0 = v15
	v20 = l2 - base.F64_lt(l0, float64(0))
	v21 = int32(6)
	if v21 <= v20 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v24 = v21
	goto L3
L2:
	;
	v24 = v20
	goto L3
L3:
	;
	if l1 == int32(1) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v27 = v20
	goto L6
L5:
	;
	v27 = v24
	goto L6
L6:
	;
	v34 = F_dtoa(m, l0, int32(4), v27, v15+int32(1852), v15+int32(1848), v15+int32(1844), v15)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return int32(0)
L8:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1852, 4)))
	if v38 == int32(9999) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	m.G0 = v15 + int32(1856)
	return v558
L10:
	;
	if base.B2i32(base.Ui32(v34) < base.Ui32(v15+int32(1840)))&base.B2i32(base.Ui32(v15) <= base.Ui32(v34)) == int32(0) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	if l4 != 0 {
		goto L21
	} else {
		goto L22
	}
L13:
	;
	if v34 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	goto L15
L15:
	;
	v60 = int32(48)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))) = uint16(v60)
	v62 = int32(1)
	if l4 == int32(0) {
		v558 = v62
		goto L9
	} else {
		goto L20
	}
L16:
	;
	goto L15
L17:
	;
	F_dlfree(m, v34)
	mBase = m.M
	goto L16
L18:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v51 == int32(0) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v55 = F_malloc_usable_size(m, v34)
	mBase = m.M
	v58 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v55))
	goto L17
L20:
	;
	v65 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(v65)
	v558 = v62
	goto L9
L21:
	;
	v67 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(v67)
	goto L23
L22:
	;
	goto L23
L23:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1844, 4)))
	v70 = v69 - v34
	if base.Ui32(v38-int32(101)) < base.Ui32(int32(-199)) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v81 = int32(2)
	goto L26
L25:
	;
	v81 = int32(1)
	goto L26
L26:
	;
	v82 = base.B2i32(base.Ui32(v38-int32(11)) < base.Ui32(int32(-19))) + v81
	v83 = l2 + l3
	if v38 <= int32(0) {
		goto L33
	} else {
		goto L34
	}
L27:
	;
	if base.B2i32(base.Ui32(v527) < base.Ui32(v15+int32(1840)))&base.B2i32(base.Ui32(v15) <= base.Ui32(v527)) == int32(0) {
		goto L166
	} else {
		goto L167
	}
L28:
	;
	if int32(0) < v38 {
		goto L102
	} else {
		goto L103
	}
L29:
	;
	v139 = v82 ^ int32(-1) - base.B2i32(int32(1) < v70) + v132
	v140 = int32(0)
	v142 = base.B2i32(v140 < v139)
	if v140 < v139 {
		goto L50
	} else {
		goto L51
	}
L30:
	;
	v127 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1852, 4))) = v127 - v38
	v132 = v20 - v127
	goto L29
L31:
	;
	if v105 == int32(0) {
		goto L28
	} else {
		goto L49
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1852, 4))) = v38 - int32(1)
	if v38 <= int32(0) {
		goto L30
	} else {
		goto L48
	}
L33:
	;
	v93 = v70 - v38 + int32(2)
	goto L35
L34:
	;
	if v38 < v70 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	if v20 < v93 {
		goto L39
	} else {
		goto L40
	}
L36:
	;
	v92 = v70 + int32(1)
	goto L38
L37:
	;
	v92 = v38
	goto L38
L38:
	;
	v93 = v92
	goto L35
L39:
	;
	if v20 < v38 {
		goto L32
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	if v38 < int32(-14) {
		goto L30
	} else {
		goto L45
	}
L42:
	;
	v105 = base.B2i32(v38 <= int32(0)) & base.B2i32(v20 <= int32(2)-v38) & base.B2i32(v82+int32(3) <= v20)
	if int32(-2) < v38 {
		goto L31
	} else {
		goto L43
	}
L43:
	;
	if v105|base.B2i32(v38 != int32(-2)) != 0 {
		goto L30
	} else {
		goto L44
	}
L44:
	;
	goto L28
L45:
	;
	if v38 < int32(16) {
		goto L28
	} else {
		goto L46
	}
L46:
	;
	if v38 < v70 {
		goto L28
	} else {
		goto L47
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1852, 4))) = v38 - int32(1)
	v132 = v20
	goto L29
L48:
	;
	v132 = v20
	goto L29
L49:
	;
	goto L30
L50:
	;
	v143 = v139
	goto L52
L51:
	;
	v143 = v140
	goto L52
L52:
	;
	if l4 == int32(0) {
		v149 = v143
		goto L53
	} else {
		goto L54
	}
L53:
	;
	if v70 <= v149 {
		v191 = v34
		v192 = v70
		goto L56
	} else {
		goto L57
	}
L54:
	;
	if v140 < v139 {
		v149 = v143
		goto L53
	} else {
		goto L55
	}
L55:
	;
	v146 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(v146)
	v149 = int32(0)
	goto L53
L56:
	;
	if base.F64_eq(l0, float64(0)) != 0 {
		v204 = l3
		goto L67
	} else {
		goto L68
	}
L57:
	;
	if base.B2i32(base.Ui32(v34) < base.Ui32(v15+int32(1840)))&base.B2i32(base.Ui32(v15) <= base.Ui32(v34)) == int32(0) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	if v34 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L59:
	;
	goto L60
L60:
	;
	v177 = F_dtoa(m, l0, int32(4), v149, v15+int32(1852), v15+int32(1848), v15+int32(1844), v15)
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L7
	} else {
		goto L65
	}
L61:
	;
	goto L60
L62:
	;
	F_dlfree(m, v34)
	mBase = m.M
	goto L61
L63:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v161 == int32(0) {
		goto L62
	} else {
		goto L64
	}
L64:
	;
	v165 = F_malloc_usable_size(m, v34)
	mBase = m.M
	v168 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v165))
	goto L62
L65:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1852, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1852, 4))) = v179 - int32(1)
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1844, 4)))
	v184 = v183 - v177
	if int32(0) < v179 {
		v191 = v177
		v192 = v184
		goto L56
	} else {
		goto L66
	}
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1852, 4))) = int32(1) - v179
	v191 = v177
	v192 = v184
	goto L56
L67:
	;
	if base.Ui32(v83) <= base.Ui32(v204) {
		goto L71
	} else {
		goto L72
	}
L68:
	;
	if l2 <= int32(0) {
		v204 = l3
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1848, 4)))
	if v197 == int32(0) {
		v204 = l3
		goto L67
	} else {
		goto L70
	}
L70:
	;
	v200 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v200)
	v204 = l3 + int32(1)
	goto L67
L71:
	;
	v212 = v204
	v213 = v191
	goto L73
L72:
	;
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 1))) = uint8(v206)
	v208 = int32(1)
	v212 = v204 + v208
	v213 = v191 + v208
	goto L73
L73:
	;
	if v192 < int32(2) {
		v250 = v212
		goto L74
	} else {
		goto L75
	}
L74:
	;
	if base.Ui32(v250) < base.Ui32(v83) {
		goto L83
	} else {
		goto L84
	}
L75:
	;
	if base.Ui32(v83) <= base.Ui32(v212) {
		v250 = v212
		goto L74
	} else {
		goto L76
	}
L76:
	;
	v217 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 1))) = uint8(v217)
	v220 = v212 + int32(1)
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1844, 4)))
	if base.Ui32(v221) <= base.Ui32(v213) {
		v250 = v220
		goto L74
	} else {
		goto L77
	}
L77:
	;
	if base.Ui32(v83) <= base.Ui32(v220) {
		v250 = v220
		goto L74
	} else {
		goto L78
	}
L78:
	;
	v228 = v213
	v229 = v220
	goto L79
L79:
	;
	v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 1))) = uint8(v236)
	v238 = int32(1)
	v239 = v229 + v238
	v241 = v228 + v238
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1844, 4)))
	if base.Ui32(v242) <= base.Ui32(v241) {
		v250 = v239
		goto L74
	} else {
		goto L81
	}
L80:
	;
	v250 = v239
	goto L74
L81:
	;
	if base.Ui32(v239) < base.Ui32(v83) {
		v228 = v241
		v229 = v239
		goto L79
	} else {
		goto L82
	}
L82:
	;
	goto L80
L83:
	;
	v258 = int32(101)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 1))) = uint8(v258)
	v262 = v250 + int32(1)
	goto L85
L84:
	;
	v262 = v250
	goto L85
L85:
	;
	if base.F64_eq(l0, float64(0)) != 0 {
		v272 = v262
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1852, 4)))
	if v273 < int32(100) {
		goto L91
	} else {
		goto L92
	}
L87:
	;
	if int32(0) < v38 {
		v272 = v262
		goto L86
	} else {
		goto L88
	}
L88:
	;
	if base.Ui32(v83) <= base.Ui32(v262) {
		v272 = v262
		goto L86
	} else {
		goto L89
	}
L89:
	;
	v268 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 1))) = uint8(v268)
	v272 = v262 + int32(1)
	goto L86
L90:
	;
	if base.Ui32(v83) <= base.Ui32(v307) {
		v523 = v307
		v527 = v191
		goto L27
	} else {
		goto L101
	}
L91:
	;
	if v273 < int32(10) {
		goto L95
	} else {
		goto L96
	}
L92:
	;
	if base.Ui32(v83) <= base.Ui32(v272) {
		goto L91
	} else {
		goto L93
	}
L93:
	;
	v277 = int32(100)
	v278 = base.I32_div_u_s(v273, v277)
	v280 = v278 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 1))) = uint8(v280)
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1852, 4)))
	v284 = base.I32_rem_s(v282, v277)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1852, 4))) = v284
	v287 = v272 + int32(1)
	if base.Ui32(v83) <= base.Ui32(v287) {
		v307 = v287
		goto L90
	} else {
		goto L94
	}
L94:
	;
	v291 = base.I32_div_s(base.I32_extend8_s(v284), int32(10))
	v293 = v291 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 1, 1))) = uint8(v293)
	v307 = v272 + int32(2)
	goto L90
L95:
	;
	v307 = v272
	goto L90
L96:
	;
	goto L97
L97:
	;
	if base.Ui32(v83) <= base.Ui32(v272) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v307 = v272
	goto L90
L99:
	;
	goto L100
L100:
	;
	v301 = base.I32_div_u_s(v273, int32(10))
	v303 = v301 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 1))) = uint8(v303)
	v307 = v272 + int32(1)
	goto L90
L101:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1852, 4)))
	v312 = base.I32_rem_s(v310, int32(10))
	v314 = v312 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 1))) = uint8(v314)
	v523 = v307 + int32(1)
	v527 = v191
	goto L27
L102:
	;
	v322 = int32(1)
	goto L104
L103:
	;
	v322 = v38
	goto L104
L104:
	;
	v327 = v20 + v322 + (base.B2i32(v38 < v70) ^ int32(-1))
	if v327 < v70 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	if v38 < v327 {
		goto L108
	} else {
		goto L109
	}
L106:
	;
	v368 = v34
	v369 = v70
	goto L107
L107:
	;
	if v369 == int32(0) {
		goto L122
	} else {
		goto L123
	}
L108:
	;
	v330 = v327
	goto L110
L109:
	;
	v330 = v38
	goto L110
L110:
	;
	if l4 == int32(0) {
		v336 = v330
		goto L111
	} else {
		goto L112
	}
L111:
	;
	if base.B2i32(base.Ui32(v34) < base.Ui32(v15+int32(1840)))&base.B2i32(base.Ui32(v15) <= base.Ui32(v34)) == int32(0) {
		goto L114
	} else {
		goto L115
	}
L112:
	;
	if v38 <= v327 {
		v336 = v330
		goto L111
	} else {
		goto L113
	}
L113:
	;
	v334 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(v334)
	v336 = v38
	goto L111
L114:
	;
	if v34 == int32(0) {
		goto L118
	} else {
		goto L119
	}
L115:
	;
	goto L116
L116:
	;
	v364 = F_dtoa(m, l0, int32(5), v336-v38, v15+int32(1852), v15+int32(1848), v15+int32(1844), v15)
	mBase = m.M
	v365 = m.ExcPending
	if v365 != 0 {
		goto L7
	} else {
		goto L121
	}
L117:
	;
	goto L116
L118:
	;
	F_dlfree(m, v34)
	mBase = m.M
	goto L117
L119:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v347 == int32(0) {
		goto L118
	} else {
		goto L120
	}
L120:
	;
	v351 = F_malloc_usable_size(m, v34)
	mBase = m.M
	v354 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v351))
	goto L118
L121:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1844, 4)))
	v368 = v364
	v369 = v366 - v364
	goto L107
L122:
	;
	v372 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v372)
	v523 = l3 + int32(1)
	v527 = v368
	goto L27
L123:
	;
	goto L124
L124:
	;
	if l2 <= int32(0) {
		v387 = l3
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1852, 4)))
	if int32(0) < v388 {
		v435 = v388
		v439 = v387
		goto L129
	} else {
		goto L130
	}
L126:
	;
	if base.F64_eq(l0, float64(0)) != 0 {
		v387 = l3
		goto L125
	} else {
		goto L127
	}
L127:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1848, 4)))
	if v380 == int32(0) {
		v387 = l3
		goto L125
	} else {
		goto L128
	}
L128:
	;
	v383 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v383)
	v387 = l3 + int32(1)
	goto L125
L129:
	;
	v445 = int32(1)
	if v369 <= int32(0) {
		goto L144
	} else {
		goto L145
	}
L130:
	;
	if base.Ui32(v387) < base.Ui32(v83) {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	v392 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 1))) = uint8(v392)
	v396 = v387 + int32(1)
	goto L133
L132:
	;
	v396 = v387
	goto L133
L133:
	;
	if v369 <= int32(0) {
		v405 = v388
		v406 = v396
		goto L134
	} else {
		goto L135
	}
L134:
	;
	if int32(0) <= v405 {
		v435 = v405
		v439 = v406
		goto L129
	} else {
		goto L137
	}
L135:
	;
	if base.Ui32(v83) <= base.Ui32(v396) {
		v405 = v388
		v406 = v396
		goto L134
	} else {
		goto L136
	}
L136:
	;
	v400 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 1))) = uint8(v400)
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1852, 4)))
	v405 = v404
	v406 = v396 + int32(1)
	goto L134
L137:
	;
	if base.Ui32(v83) <= base.Ui32(v406) {
		v435 = v405
		v439 = v406
		goto L129
	} else {
		goto L138
	}
L138:
	;
	v416 = v406
	goto L139
L139:
	;
	v422 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 1))) = uint8(v422)
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1852, 4)))
	v425 = int32(1)
	v426 = v424 + v425
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1852, 4))) = v426
	v429 = v416 + v425
	if int32(-2) < v424 {
		v435 = v426
		v439 = v429
		goto L129
	} else {
		goto L141
	}
L140:
	;
	v435 = v426
	v439 = v429
	goto L129
L141:
	;
	if base.Ui32(v429) < base.Ui32(v83) {
		v416 = v429
		goto L139
	} else {
		goto L142
	}
L142:
	;
	goto L140
L143:
	;
	if v486 < v489 {
		v523 = v488
		v527 = v368
		goto L27
	} else {
		goto L160
	}
L144:
	;
	v486 = v435
	v488 = v439
	v489 = v445
	goto L143
L145:
	;
	goto L146
L146:
	;
	if base.Ui32(v83) <= base.Ui32(v439) {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v486 = v435
	v488 = v439
	v489 = v445
	goto L143
L148:
	;
	goto L149
L149:
	;
	v454 = v445
	v455 = v439
	goto L150
L150:
	;
	v462 = int32(1)
	v464 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454+v368-v462)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 0, 1))) = uint8(v464)
	v467 = v455 + v462
	v468 = base.B2i32(v369 <= v454)
	if v369 <= v454 {
		v476 = v467
		goto L152
	} else {
		goto L153
	}
L151:
	;
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1852, 4)))
	v486 = v483
	v488 = v476
	v489 = v478
	goto L143
L152:
	;
	v478 = v454 + int32(1)
	if v468 == int32(0) {
		goto L156
	} else {
		goto L157
	}
L153:
	;
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1852, 4)))
	if v454 != v469 {
		v476 = v467
		goto L152
	} else {
		goto L154
	}
L154:
	;
	if base.Ui32(v83) <= base.Ui32(v467) {
		v476 = v467
		goto L152
	} else {
		goto L155
	}
L155:
	;
	v472 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 1, 1))) = uint8(v472)
	v476 = v455 + int32(2)
	goto L152
L156:
	;
	if base.Ui32(v476) < base.Ui32(v83) {
		v454 = v478
		v455 = v476
		goto L150
	} else {
		goto L159
	}
L157:
	;
	goto L158
L158:
	;
	goto L151
L159:
	;
	goto L158
L160:
	;
	if base.Ui32(v83) <= base.Ui32(v488) {
		v523 = v488
		v527 = v368
		goto L27
	} else {
		goto L161
	}
L161:
	;
	v502 = v488
	v503 = v489
	goto L162
L162:
	;
	v510 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 0, 1))) = uint8(v510)
	v513 = v502 + int32(1)
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1852, 4)))
	if v514 <= v503 {
		v523 = v513
		v527 = v368
		goto L27
	} else {
		goto L164
	}
L163:
	;
	v523 = v513
	v527 = v368
	goto L27
L164:
	;
	if base.Ui32(v513) < base.Ui32(v83) {
		v502 = v513
		v503 = v503 + int32(1)
		goto L162
	} else {
		goto L165
	}
L165:
	;
	goto L163
L166:
	;
	if v527 == int32(0) {
		goto L170
	} else {
		goto L171
	}
L167:
	;
	goto L168
L168:
	;
	v550 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 0, 1))) = uint8(v550)
	v558 = v523 - l3
	goto L9
L169:
	;
	goto L168
L170:
	;
	F_dlfree(m, v527)
	mBase = m.M
	goto L169
L171:
	;
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v541 == int32(0) {
		goto L170
	} else {
		goto L172
	}
L172:
	;
	v545 = F_malloc_usable_size(m, v527)
	mBase = m.M
	v548 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v545))
	goto L170
}
func F_my_lengthsp_8bit(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	v6 = l1 + l2
	if base.Ui32(l2) < base.Ui32(int32(21)) {
		v50 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if base.Ui32(v50) <= base.Ui32(l1) {
		v67 = v50
		goto L22
	} else {
		goto L23
	}
L2:
	;
	v10 = v6 & int32(-4)
	if base.Ui32(v10) <= base.Ui32(l1) {
		v50 = v6
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if base.Ui32(v6) <= base.Ui32(v10) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v32 = (l1 + int32(3)) & int32(-4)
	if base.Ui32(v10) <= base.Ui32(v32) {
		goto L12
	} else {
		goto L13
	}
L5:
	;
	v26 = v6
	goto L4
L6:
	;
	goto L7
L7:
	;
	v13 = v6
	goto L8
L8:
	;
	v19 = v13 - int32(1)
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	if v20 != int32(32) {
		v50 = v13
		goto L1
	} else {
		goto L10
	}
L9:
	;
	v26 = v19
	goto L4
L10:
	;
	if base.Ui32(v10) < base.Ui32(v19) {
		v13 = v19
		goto L8
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	v50 = v26
	goto L1
L13:
	;
	goto L14
L14:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26-int32(1))), 0, 1))))
	if v36 != int32(32) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v50 = v26
	goto L1
L16:
	;
	goto L17
L17:
	;
	v41 = v26
	goto L18
L18:
	;
	if base.Ui32(v41) <= base.Ui32(v32) {
		v50 = v41
		goto L1
	} else {
		goto L20
	}
L19:
	;
	v50 = v41
	goto L1
L20:
	;
	v46 = v41 - int32(4)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	if v47 == int32(538976288) {
		v41 = v46
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	return v67 - l1
L23:
	;
	v56 = v50
	goto L24
L24:
	;
	v62 = v56 - int32(1)
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))))
	if v63 != int32(32) {
		v67 = v56
		goto L22
	} else {
		goto L26
	}
L25:
	;
	v67 = v62
	goto L22
L26:
	;
	if base.Ui32(l1) < base.Ui32(v62) {
		v56 = v62
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
}
func F_my_like_range_win1250ch(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v132, v132__h uint64
	_, _ = v132, v132__h
	var v133 int32
	_ = v133
	var v135, v135__h uint64
	_, _ = v135, v135__h
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v156 int32
	_ = v156
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v243 int32
	_ = v243
	var v251 int32
	_ = v251
	var v259 int32
	_ = v259
	var v267 int32
	_ = v267
	var v275 int32
	_ = v275
	var v283 int32
	_ = v283
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	v18 = l6 + l7
	v19 = int32(1)
	if l2 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v98&int32(16) != 0 {
		goto L22
	} else {
		goto L23
	}
L2:
	;
	v85 = l7
	v88 = l8
	v94 = v19
	goto L1
L3:
	;
	goto L4
L4:
	;
	if l6 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v85 = l7
	v88 = l8
	v94 = v19
	goto L1
L6:
	;
	goto L7
L7:
	;
	v24 = l1 + l2
	v27 = int32(255)
	v34 = l1
	v38 = l7
	v41 = l8
	v44 = l6 - int32(1)
	v47 = v19
	goto L8
L8:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
	if l3&v27 == v50 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v85 = v72
	v88 = v70
	v94 = v68
	goto L1
L10:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 13779520, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))) = uint8(v60)
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 13779776, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))) = uint8(v63)
	if v59 == int32(32) {
		goto L17
	} else {
		goto L18
	}
L11:
	;
	v53 = v34 + int32(1)
	if v53 != v24 {
		v58 = v53
		goto L10
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	if v50 == l4&v27 {
		v85 = v38
		v88 = v41
		v94 = v47
		goto L1
	} else {
		goto L15
	}
L14:
	;
	goto L13
L15:
	;
	if v50 == l5&v27 {
		v85 = v38
		v88 = v41
		v94 = v47
		goto L1
	} else {
		goto L16
	}
L16:
	;
	v58 = v34
	goto L10
L17:
	;
	v68 = v47
	goto L19
L18:
	;
	v68 = int32(0)
	goto L19
L19:
	;
	v69 = int32(1)
	v70 = v41 + v69
	v72 = v38 + v69
	v74 = v58 + v69
	if v74 == v24 {
		v85 = v72
		v88 = v70
		v94 = v68
		goto L1
	} else {
		goto L20
	}
L20:
	;
	if v44 != int32(0) {
		v34 = v74
		v38 = v72
		v41 = v70
		v44 = v44 - int32(1)
		v47 = v68
		goto L8
	} else {
		goto L21
	}
L21:
	;
	goto L9
L22:
	;
	v101 = v85 - l7
	goto L24
L23:
	;
	v101 = l6
	goto L24
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 0, 4))) = v101
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l10)), 0, 4))) = l6
	if v85 == v18 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	return base.I32_extend8_s(v94)
L26:
	;
	v105 = v18 - v85
	if base.Ui32(v105) < base.Ui32(int32(16)) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v164 = (v18 - v156) & int32(7)
	if v164 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L28:
	;
	v147 = v88
	v156 = v85
	goto L27
L29:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v85-v88) {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v112 = v105 & int32(-16)
	v116 = v112
	v120 = v85
	v123 = v88
	goto L31
L31:
	;
	v132, v132__h = 0x2020202020202020, 0x2020202020202020
	v133 = int32(0)
	base.Simd_p_v128_store(m, v120, v133, v132, v132__h)
	v135, v135__h = 0xffffffffffffffff, 0xffffffffffffffff
	base.Simd_p_v128_store(m, v123, v133, v135, v135__h)
	v138 = int32(16)
	v143 = v116 - v138
	if v143 != 0 {
		v116 = v143
		v120 = v120 + v138
		v123 = v123 + v138
		goto L31
	} else {
		goto L33
	}
L32:
	;
	if v105 == v112 {
		goto L25
	} else {
		goto L34
	}
L33:
	;
	goto L32
L34:
	;
	v147 = v88 + v112
	v156 = v85 + v112
	goto L27
L35:
	;
	if base.Ui32(int32(-8)) < base.Ui32(v156-v18) {
		goto L25
	} else {
		goto L42
	}
L36:
	;
	v196 = v147
	v199 = v156
	goto L35
L37:
	;
	goto L38
L38:
	;
	v169 = v147
	v172 = v156
	v175 = v164
	goto L39
L39:
	;
	v184 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 1))) = uint8(v184)
	v186 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 1))) = uint8(v186)
	v188 = int32(1)
	v189 = v169 + v188
	v191 = v172 + v188
	v193 = v175 - v188
	if v193 != 0 {
		v169 = v189
		v172 = v191
		v175 = v193
		goto L39
	} else {
		goto L41
	}
L40:
	;
	v196 = v189
	v199 = v191
	goto L35
L41:
	;
	goto L40
L42:
	;
	v216 = v196
	v219 = v199
	goto L43
L43:
	;
	v231 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 1))) = uint8(v231)
	v233 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 1))) = uint8(v233)
	v235 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219+v235)), 0, 1))) = uint8(v231)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+v235)), 0, 1))) = uint8(v233)
	v243 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219+v243)), 0, 1))) = uint8(v231)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+v243)), 0, 1))) = uint8(v233)
	v251 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219+v251)), 0, 1))) = uint8(v231)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+v251)), 0, 1))) = uint8(v233)
	v259 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219+v259)), 0, 1))) = uint8(v231)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+v259)), 0, 1))) = uint8(v233)
	v267 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219+v267)), 0, 1))) = uint8(v231)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+v267)), 0, 1))) = uint8(v233)
	v275 = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219+v275)), 0, 1))) = uint8(v231)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+v275)), 0, 1))) = uint8(v233)
	v283 = int32(7)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219+v283)), 0, 1))) = uint8(v231)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+v283)), 0, 1))) = uint8(v233)
	v291 = int32(8)
	v294 = v219 + v291
	if v294 != v18 {
		v216 = v216 + v291
		v219 = v294
		goto L43
	} else {
		goto L45
	}
L44:
	;
	goto L25
L45:
	;
	goto L44
}
func F_my_malloc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v87 int32
	_ = v87
	v3 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	if base.Ui32(int32(-16777217)) < base.Ui32(l0) {
		v87 = v3
		m.G0 = v9 + int32(16)
		return v87
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18892812, 0, 4)))
		if l1&int32(24) != 0 {
			v18 = int32(0)
		} else {
			v18 = v15
		}
		v19 = v18 | l1
		v20 = int32(1)
		if base.Ui32(l0) <= base.Ui32(v20) {
			v23 = v20
		} else {
			v23 = l0
		}
		v27 = (v23 + int32(7)) & int32(-8)
		v29 = v27 + int32(16)
		v30 = F___wrap_malloc(m, v29)
		mBase = m.M
		v33 = m.ExcPending
		if v33 != 0 {
			return int32(0)
		} else {
			if v30 == int32(0) {
				v36 = m.G1
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
				v38 = m.G1
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(368))), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = v37
				v44 = v19 & int32(8)
				if v44 != 0 {
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126888, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126884, 0, 4))) = v47
				} else {
				}
				if v19&int32(24) != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v27
					F_my_error(m, int32(5), int32(4164), v9)
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
						return int32(0)
					} else {
						if v44 == int32(0) {
							v87 = v3
							m.G0 = v9 + int32(16)
							return v87
						} else {
							F_abort(m)
							mBase = m.M
							v59 = m.ExcPending
							if v59 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						}
					}
				} else {
					if v44 == int32(0) {
						v87 = v3
						m.G0 = v9 + int32(16)
						return v87
					} else {
						F_abort(m)
						mBase = m.M
						v59 = m.ExcPending
						if v59 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4))) = int32(0)
				v65 = int32(base.Ui32(v19)>>(uint(int32(16))%32)) & int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4))) = v65 | v27 | int32(2)
				v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519720, 0, 4)))
				m.T0[v72].(func(*base.Module, int64, int32))(m, base.I64_extend_i32_u(v29), v65)
				mBase = m.M
				v74 = m.ExcPending
				if v74 != 0 {
					return int32(0)
				} else {
					v76 = v30 + int32(16)
					if v19&int32(32) == int32(0) {
						v87 = v76
					} else {
						if v27 == int32(0) {
							v87 = v76
						} else {
							base.MemoryFill(m, v76, int32(0), v27)
							v87 = v76
						}
					}
					m.G0 = v9 + int32(16)
					return v87
				}
			}
		}
	}
}
func F_my_max_str_8bit_simple(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	if base.Ui32(l2) < base.Ui32(l3) {
		v6 = l2
	} else {
		v6 = l3
	}
	if v6 != 0 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
		base.MemoryFill(m, l1, v7, v6)
	} else {
	}
	return v6
}
func F_my_message_stderr(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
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
	var v34 int32
	_ = v34
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8963616, 0, 4)))
	v6 = F_fflush(m, v5)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		if l2&int32(1152) == int32(0) {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
			if l2&int32(4) != 0 {
				F_fputc(m, int32(7), v13)
				mBase = m.M
				v18 = m.ExcPending
				if v18 != 0 {
					return
				} else {
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18891756, 0, 4)))
					if v20 != 0 {
						v21 = F_fputs(m, v20, v13)
						mBase = m.M
						v22 = m.ExcPending
						if v22 != 0 {
							return
						} else {
							v26 = F_fwrite(m, int32(8928244), int32(2), int32(1), v13)
							mBase = m.M
							v27 = m.ExcPending
							if v27 != 0 {
								return
							} else {
								v28 = F_fputs(m, l1, v13)
								mBase = m.M
								v29 = m.ExcPending
								if v29 != 0 {
									return
								} else {
									F_fputc(m, int32(10), v13)
									mBase = m.M
									v32 = m.ExcPending
									if v32 != 0 {
										return
									} else {
										v33 = F_fflush(m, v13)
										mBase = m.M
										v34 = m.ExcPending
										if v34 != 0 {
											return
										} else {
											return
										}
									}
								}
							}
						}
					} else {
						v28 = F_fputs(m, l1, v13)
						mBase = m.M
						v29 = m.ExcPending
						if v29 != 0 {
							return
						} else {
							F_fputc(m, int32(10), v13)
							mBase = m.M
							v32 = m.ExcPending
							if v32 != 0 {
								return
							} else {
								v33 = F_fflush(m, v13)
								mBase = m.M
								v34 = m.ExcPending
								if v34 != 0 {
									return
								} else {
									return
								}
							}
						}
					}
				}
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18891756, 0, 4)))
				if v20 != 0 {
					v21 = F_fputs(m, v20, v13)
					mBase = m.M
					v22 = m.ExcPending
					if v22 != 0 {
						return
					} else {
						v26 = F_fwrite(m, int32(8928244), int32(2), int32(1), v13)
						mBase = m.M
						v27 = m.ExcPending
						if v27 != 0 {
							return
						} else {
							v28 = F_fputs(m, l1, v13)
							mBase = m.M
							v29 = m.ExcPending
							if v29 != 0 {
								return
							} else {
								F_fputc(m, int32(10), v13)
								mBase = m.M
								v32 = m.ExcPending
								if v32 != 0 {
									return
								} else {
									v33 = F_fflush(m, v13)
									mBase = m.M
									v34 = m.ExcPending
									if v34 != 0 {
										return
									} else {
										return
									}
								}
							}
						}
					}
				} else {
					v28 = F_fputs(m, l1, v13)
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						return
					} else {
						F_fputc(m, int32(10), v13)
						mBase = m.M
						v32 = m.ExcPending
						if v32 != 0 {
							return
						} else {
							v33 = F_fflush(m, v13)
							mBase = m.M
							v34 = m.ExcPending
							if v34 != 0 {
								return
							} else {
								return
							}
						}
					}
				}
			}
		} else {
			return
		}
	}
}
func F_my_min_str_8bit_simple_nopad(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return int32(0)
}
func F_my_numchars_utf32(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return int32(base.Ui32(l2-l1) >> (uint(int32(2)) % 32))
}
func F_my_read_charset_file(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h uint64
	_, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int64
	_ = v47
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126, v126__h uint64
	_, _ = v126, v126__h
	var v127 int32
	_ = v127
	var v132, v132__h uint64
	_, _ = v132, v132__h
	var v139, v139__h uint64
	_, _ = v139, v139__h
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v146, v146__h uint64
	_, _ = v146, v146__h
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v182 int32
	_ = v182
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v209, v209__h uint64
	_, _ = v209, v209__h
	var v210, v210__h uint64
	_, _ = v210, v210__h
	var v212 int32
	_ = v212
	var v221, v221__h uint64
	_, _ = v221, v221__h
	var v222, v222__h uint64
	_, _ = v222, v222__h
	var v223 int32
	_ = v223
	var v226, v226__h uint64
	_, _ = v226, v226__h
	var v230, v230__h uint64
	_, _ = v230, v230__h
	var v231 int32
	_ = v231
	var v232, v232__h uint64
	_, _ = v232, v232__h
	var v233, v233__h uint64
	_, _ = v233, v233__h
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v244, v244__h uint64
	_, _ = v244, v244__h
	var v245, v245__h uint64
	_, _ = v245, v245__h
	var v247, v247__h uint64
	_, _ = v247, v247__h
	var v248 int32
	_ = v248
	var v259 int32
	_ = v259
	var v262, v262__h uint64
	_, _ = v262, v262__h
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v343 int32
	_ = v343
	var v349 int32
	_ = v349
	v9 = m.G0
	v11 = v9 - int32(160)
	m.G0 = v11
	v15 = F_my_stat(m, l1, v11+int32(16), l2)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return
	} else {
		if v15 == int32(0) {
			m.G0 = v11 + int32(160)
			return
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 4)))
			if base.Ui32(int32(1048576)) < base.Ui32(v19) {
				m.G0 = v11 + int32(160)
				return
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893404, 0, 4)))
				v24 = F_my_malloc(m, v19, l2)
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return
				} else {
					if v24 == int32(0) {
						m.G0 = v11 + int32(160)
						return
					} else {
						v29 = F_my_open(m, l1, int32(67108864), l2)
						mBase = m.M
						v30 = m.ExcPending
						if v30 != 0 {
							return
						} else {
							if v29 < int32(0) {
								F_my_free(m, v24)
								mBase = m.M
								v349 = m.ExcPending
								if v349 != 0 {
									return
								} else {
									m.G0 = v11 + int32(160)
									return
								}
							} else {
								v33 = F_my_read(m, v29, v24, v19, l2)
								mBase = m.M
								v34 = m.ExcPending
								if v34 != 0 {
									return
								} else {
									v35 = F_my_close(m, v29, l2)
									mBase = m.M
									v36 = m.ExcPending
									if v36 != 0 {
										return
									} else {
										if v19 != v33 {
											F_my_free(m, v24)
											mBase = m.M
											v349 = m.ExcPending
											if v349 != 0 {
												return
											} else {
												m.G0 = v11 + int32(160)
												return
											}
										} else {
											v38 = m.G0
											v40 = v38 - int32(2224)
											m.G0 = v40
											v44 = int32(0)
											base.MemoryFill(m, v40+int32(1788), v44, int32(112))
											v47 = int64(0)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1717, 8))) = v47
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1712, 8))) = v47
											v52 = v40 + int32(1904)
											base.MemoryFill(m, v52, v44, int32(320))
											v58 = v40 + int32(2048)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 280, 4))) = v58
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 284, 4))) = v58
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 276, 4))) = int32(128)
											v64 = v40 + int32(1904)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 304, 4))) = int32(673)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 308, 4))) = int32(674)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 312, 4))) = int32(675)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1900, 4))) = l0
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 300, 4))) = v40 + int32(12)
											v83 = F_my_xml_parse(m, v64, v24, v19)
											mBase = m.M
											v84 = m.ExcPending
											if v84 != 0 {
												return
											} else {
												F_my_xml_parser_free(m, v40+int32(1904))
												mBase = m.M
												v88 = m.ExcPending
												if v88 != 0 {
													return
												} else {
													v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1712, 4)))
													v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1900, 4)))
													v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+int32(140))), 0, 4)))
													m.T0[v93].(func(*base.Module, int32))(m, v89)
													mBase = m.M
													v95 = m.ExcPending
													if v95 != 0 {
														return
													} else {
														if v83 == int32(0) {
															m.G0 = v40 + int32(2224)
															if v83 == int32(0) {
																F_my_free(m, v24)
																mBase = m.M
																v349 = m.ExcPending
																if v349 != 0 {
																	return
																} else {
																	m.G0 = v11 + int32(160)
																	return
																}
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l0
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = l1
																F_my_printf_error(m, int32(22), int32(8517352), int32(0), v11)
																mBase = m.M
																v343 = m.ExcPending
																if v343 != 0 {
																	return
																} else {
																	F_my_free(m, v24)
																	mBase = m.M
																	v349 = m.ExcPending
																	if v349 != 0 {
																		return
																	} else {
																		m.G0 = v11 + int32(160)
																		return
																	}
																}
															}
														} else {
															v102 = F_strlen(m, v40+int32(1912))
															mBase = m.M
															if base.Ui32(int32(127)) < base.Ui32(v102+int32(32)) {
																m.G0 = v40 + int32(2224)
																if v83 == int32(0) {
																	F_my_free(m, v24)
																	mBase = m.M
																	v349 = m.ExcPending
																	if v349 != 0 {
																		return
																	} else {
																		m.G0 = v11 + int32(160)
																		return
																	}
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l0
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = l1
																	F_my_printf_error(m, int32(22), int32(8517352), int32(0), v11)
																	mBase = m.M
																	v343 = m.ExcPending
																	if v343 != 0 {
																		return
																	} else {
																		F_my_free(m, v24)
																		mBase = m.M
																		v349 = m.ExcPending
																		if v349 != 0 {
																			return
																		} else {
																			m.G0 = v11 + int32(160)
																			return
																		}
																	}
																}
															} else {
																v108 = v40 + int32(1904)
																v109 = int32(0)
																v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 288, 4)))
																v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 292, 4)))
																if base.Ui32(v116) <= base.Ui32(v115) {
																	v175 = v109
																} else {
																	v118 = v116 - v115
																	if base.Ui32(v118) < base.Ui32(int32(4)) {
																		v153 = v115
																		v154 = v109
																		v160 = v153
																		v161 = v154
																		for {
																			v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
																			v170 = v161 + base.B2i32(v167 == int32(10))
																			v172 = v160 + int32(1)
																			if v172 != v116 {
																				v160 = v172
																				v161 = v170
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v175 = v170
																	} else {
																		v122 = v118 & int32(-4)
																		v125 = v122
																		v126, v126__h = 0x0, 0x0
																		v127 = v115
																		for {
																			v139, v139__h = base.Simd_p_fx291(m, v127, v126, v126__h, 0xa0a0a0a0a0a0a0a, 0xa0a0a0a0a0a0a0a, 0x100000001, 0x100000001)
																			v140 = int32(4)
																			v143 = v125 - v140
																			if v143 != 0 {
																				v125 = v143
																				v126, v126__h = v139, v139__h
																				v127 = v127 + v140
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v146, v146__h = base.Simd_p_fx96(m, v139, v139__h)
																		__sv1, __sv1__h = base.Simd_p_fx97(m, v146, v146__h)
																		v151 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
																		if v118 == v122 {
																			v175 = v151
																		} else {
																			v153 = v115 + v122
																			v154 = v151
																			v160 = v153
																			v161 = v154
																			for {
																				v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
																				v170 = v161 + base.B2i32(v167 == int32(10))
																				v172 = v160 + int32(1)
																				if v172 != v116 {
																					v160 = v172
																					v161 = v170
																					continue
																				} else {
																					break
																				}
																				break
																			}
																			v175 = v170
																		}
																	}
																}
																v182 = v40 + int32(1904)
																v194 = m.G0
																v196 = v194 - int32(16)
																v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 288, 4)))
																v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 292, 4)))
																if base.Ui32(v198) <= base.Ui32(v197) {
																	v305 = v197
																} else {
																	v200 = v198 - v197
																	if base.Ui32(v200) < base.Ui32(int32(4)) {
																		v273 = v197
																		v274 = v197
																		v285 = v273
																		v286 = v274
																		for {
																			v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 1))))
																			if v297 == int32(10) {
																				v300 = v285
																			} else {
																				v300 = v286
																			}
																			v302 = v285 + int32(1)
																			if v302 != v198 {
																				v285 = v302
																				v286 = v300
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v305 = v300
																	} else {
																		v204 = v200 & int32(-4)
																		v209, v209__h = 0x0, 0x0
																		v210, v210__h = base.Simd_p_i32x4_splat(v197)
																		v212 = int32(0)
																		for {
																			v221, v221__h = 0x100000000, 0x300000002
																			v222, v222__h = base.Simd_p_fx10(m, v197+v212, v221, v221__h)
																			v223 = int32(0)
																			v230, v230__h = base.Simd_p_fx11(m, base.Simd_p_i32x4_extract_lane(v222, v222__h, v223), 0xa0a0a0a0a0a0a0a, 0xa0a0a0a0a0a0a0a)
																			v231 = base.Simd_p_v128_any_true(v230, v230__h)
																			if v231 != 0 {
																				v232, v232__h = v222, v222__h
																			} else {
																				v232, v232__h = v210, v210__h
																			}
																			if v231 != 0 {
																				v233, v233__h = v230, v230__h
																			} else {
																				v233, v233__h = v209, v209__h
																			}
																			v235 = v212 + int32(4)
																			if v204 != v235 {
																				v209, v209__h = v233, v233__h
																				v210, v210__h = v232, v232__h
																				v212 = v235
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v237 = int32(0)
																		v240 = int32(31)
																		v245, v245__h = 0xf0e0d0c0b0a0908, 0x302010003020100
																		v247, v247__h = base.Simd_p_fx12(m, v196, v232, v232__h, v221, v221__h, 0x0, 0x0, v233, v233__h, v245, v245__h)
																		v248 = int32(1)
																		__sv2, __sv2__h = base.Simd_p_fx13(m, base.Simd_p_i32x4_extract_lane(v247, v247__h, v248), v247, v247__h)
																		v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196|base.Simd_p_i32x4_extract_lane(__sv2, __sv2__h, v237)&int32(3)<<(uint(int32(2))%32))), 0, 4)))
																		v262, v262__h = base.Simd_p_fx14(m, v233, v233__h, v245, v245__h)
																		__sv3, __sv3__h = base.Simd_p_fx15(m, base.Simd_p_i32x4_extract_lane(v262, v262__h, v248), v262, v262__h)
																		if base.Simd_p_i32x4_extract_lane(__sv3, __sv3__h, v237)&v248 != 0 {
																			v271 = v259
																		} else {
																			v271 = v197
																		}
																		if v200 == v204 {
																			v305 = v271
																		} else {
																			v273 = v197 + v204
																			v274 = v271
																			v285 = v273
																			v286 = v274
																			for {
																				v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 1))))
																				if v297 == int32(10) {
																					v300 = v285
																				} else {
																					v300 = v286
																				}
																				v302 = v285 + int32(1)
																				if v302 != v198 {
																					v285 = v302
																					v286 = v300
																					continue
																				} else {
																					break
																				}
																				break
																			}
																			v305 = v300
																		}
																	}
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 4))) = v40 + int32(1912)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4))) = v198 - v305
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = v175 + int32(1)
																v328 = F_snprintf(m, l0, int32(128), int32(8516879), v40)
																mBase = m.M
																v329 = m.ExcPending
																if v329 != 0 {
																	return
																} else {
																	m.G0 = v40 + int32(2224)
																	if v83 == int32(0) {
																		F_my_free(m, v24)
																		mBase = m.M
																		v349 = m.ExcPending
																		if v349 != 0 {
																			return
																		} else {
																			m.G0 = v11 + int32(160)
																			return
																		}
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l0
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = l1
																		F_my_printf_error(m, int32(22), int32(8517352), int32(0), v11)
																		mBase = m.M
																		v343 = m.ExcPending
																		if v343 != 0 {
																			return
																		} else {
																			F_my_free(m, v24)
																			mBase = m.M
																			v349 = m.ExcPending
																			if v349 != 0 {
																				return
																			} else {
																				m.G0 = v11 + int32(160)
																				return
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
				}
			}
		}
	}
}
func F_my_realpath(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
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
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v113 int32
	_ = v113
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v217 int32
	_ = v217
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v240 int32
	_ = v240
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v281 int32
	_ = v281
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v308 int32
	_ = v308
	var v318 int32
	_ = v318
	var v328 int32
	_ = v328
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v342 int32
	_ = v342
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v364 int32
	_ = v364
	var v369 int32
	_ = v369
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v412 int32
	_ = v412
	var v417 int32
	_ = v417
	var v421 int32
	_ = v421
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v433 int32
	_ = v433
	var v444 int32
	_ = v444
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v458 int32
	_ = v458
	var v463 int32
	_ = v463
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v485 int32
	_ = v485
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v494 int32
	_ = v494
	var v499 int32
	_ = v499
	var v502 int32
	_ = v502
	var v510 int32
	_ = v510
	var v515 int32
	_ = v515
	var v521 int32
	_ = v521
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v532 int32
	_ = v532
	var v546 int32
	_ = v546
	var v557 int32
	_ = v557
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v565 int32
	_ = v565
	var v568 int32
	_ = v568
	var v570 int32
	_ = v570
	var v572 int32
	_ = v572
	var v580 int32
	_ = v580
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v613 int32
	_ = v613
	var v638 int32
	_ = v638
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v660 int32
	_ = v660
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v669 int32
	_ = v669
	var v674 int32
	_ = v674
	var v681 int32
	_ = v681
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v686 int32
	_ = v686
	var v690 int32
	_ = v690
	var v693 int32
	_ = v693
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v700 int32
	_ = v700
	var v702 int32
	_ = v702
	v3 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(4112)
	m.G0 = v18
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v21 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v18 + int32(4112)
	return v702
L2:
	;
	v22 = l1
	goto L4
L3:
	;
	v22 = int32(13678164)
	goto L4
L4:
	;
	v24 = v18 + int32(16)
	v25 = m.G0
	v27 = v25 - int32(8208)
	m.G0 = v27
	if v22 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	m.G0 = v27 + int32(8208)
	if v638 != 0 {
		goto L169
	} else {
		goto L170
	}
L6:
	;
	v31 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(28)
	v638 = int32(0)
	goto L5
L7:
	;
	goto L8
L8:
	;
	v35 = int32(4097)
	v38 = F_memchr(m, v22, int32(0), v35)
	mBase = m.M
	if v38 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if v40 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v40 = v38 - v22
	goto L12
L11:
	;
	v40 = v35
	goto L12
L12:
	;
	goto L9
L13:
	;
	v43 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = int32(44)
	v638 = int32(0)
	goto L5
L14:
	;
	goto L15
L15:
	;
	if base.Ui32(int32(4096)) <= base.Ui32(v40) {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	v638 = int32(0)
	goto L5
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 0, 4))) = int32(37)
	goto L16
L18:
	;
	v49 = m.G1
	v613 = v49
	goto L17
L19:
	;
	goto L20
L20:
	;
	v51 = int32(4096) - v40
	v53 = v40 + int32(1)
	if v53 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	base.MemoryCopy(m, v27+int32(4096)+v51, v22, v53)
	goto L23
L22:
	;
	goto L23
L23:
	;
	v58 = m.G1
	v63 = v51
	v64 = v3
	v66 = v3
	v68 = v3
	v73 = v3
	goto L24
L24:
	;
	v76 = v27 + int32(4096) + v63
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))))
	if v77 == int32(47) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v580 = v565
	goto L166
L27:
	;
	v80 = int32(1)
	v82 = v63 + v80
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+(v27+int32(4096)))), 0, 1))))
	v87 = int32(47)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))) = uint8(v87)
	if v86 != v87 {
		v101 = v80
		goto L30
	} else {
		goto L31
	}
L28:
	;
	goto L29
L29:
	;
	goto L37
L30:
	;
	v565 = v82
	v568 = v101
	v570 = int32(0)
	v572 = int32(0)
	goto L26
L31:
	;
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+v63+int32(4098))), 0, 1))))
	if v95 == int32(47) {
		v101 = v80
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v98 = int32(47)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1, 1))) = uint8(v98)
	v101 = int32(2)
	goto L30
L33:
	;
	v226 = v225 - v76
	if v226|v66 != 0 {
		goto L70
	} else {
		goto L71
	}
L34:
	;
	v225 = v217
	goto L33
L35:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
	v166 = int32(-2139062144)
	if (int32(16843008)-v163|v163)&v166 != v166 {
		v195 = v159
		goto L60
	} else {
		goto L61
	}
L36:
	;
	v122 = v76 + int32(1)
	if v122&int32(3) == int32(0) {
		goto L45
	} else {
		goto L46
	}
L37:
	;
	if v76&int32(3) == int32(0) {
		v159 = v76
		goto L35
	} else {
		goto L40
	}
L40:
	;
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))))
	if v113 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v225 = v76
	goto L33
L42:
	;
	goto L43
L43:
	;
	if v113 != int32(47) {
		goto L36
	} else {
		goto L44
	}
L44:
	;
	v225 = v76
	goto L33
L45:
	;
	v159 = v122
	goto L35
L46:
	;
	goto L47
L47:
	;
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
	if v127 == int32(0) {
		v217 = v122
		goto L34
	} else {
		goto L48
	}
L48:
	;
	if v127 == int32(47) {
		v217 = v122
		goto L34
	} else {
		goto L49
	}
L49:
	;
	v134 = v76 + int32(2)
	if v134&int32(3) == int32(0) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v159 = v134
	goto L35
L51:
	;
	goto L52
L52:
	;
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))))
	if v139 == int32(0) {
		v217 = v134
		goto L34
	} else {
		goto L53
	}
L53:
	;
	if v139 == int32(47) {
		v217 = v134
		goto L34
	} else {
		goto L54
	}
L54:
	;
	v145 = int32(3)
	v146 = v76 + v145
	if v146&v145 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v159 = v146
	goto L35
L56:
	;
	goto L57
L57:
	;
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))))
	if v151 == int32(0) {
		v217 = v146
		goto L34
	} else {
		goto L58
	}
L58:
	;
	if v151 == int32(47) {
		v217 = v146
		goto L34
	} else {
		goto L59
	}
L59:
	;
	v159 = v76 + int32(4)
	goto L35
L60:
	;
	v204 = v195 - int32(1)
	goto L66
L61:
	;
	v172 = v159
	v174 = v163
	goto L62
L62:
	;
	v178 = v174 ^ int32(791621423)
	v181 = int32(-2139062144)
	if (int32(16843008)-v178|v178)&v181 != v181 {
		v195 = v172
		goto L60
	} else {
		goto L64
	}
L63:
	;
	v195 = v187
	goto L60
L64:
	;
	v187 = v172 + int32(4)
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4)))
	v191 = int32(-2139062144)
	if (int32(16843008)-v188|v188)&v191 == v191 {
		v172 = v187
		v174 = v188
		goto L62
	} else {
		goto L65
	}
L65:
	;
	goto L63
L66:
	;
	v208 = v204 + int32(1)
	v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 1))))
	if v209 == int32(0) {
		v217 = v208
		goto L34
	} else {
		goto L68
	}
L67:
	;
	v217 = v208
	goto L34
L68:
	;
	if v209 != int32(47) {
		v204 = v208
		goto L66
	} else {
		goto L69
	}
L69:
	;
	goto L67
L70:
	;
	if v226 != int32(1) {
		goto L73
	} else {
		goto L74
	}
L71:
	;
	goto L72
L72:
	;
	v417 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+v64)), 0, 1))) = uint8(v417)
	v421 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))))
	if v421 == int32(47) {
		v546 = v64
		goto L132
	} else {
		goto L133
	}
L73:
	;
	if v64 == int32(0) {
		v254 = v63
		v255 = v226
		goto L76
	} else {
		goto L77
	}
L74:
	;
	v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))))
	if v230 != int32(46) {
		goto L73
	} else {
		goto L75
	}
L75:
	;
	v565 = v63 + int32(1)
	v568 = v64
	v570 = v66
	v572 = v68
	goto L26
L76:
	;
	v256 = v64 + v255
	if base.Ui32(int32(4095)) < base.Ui32(v256) {
		v613 = v58
		goto L17
	} else {
		goto L80
	}
L77:
	;
	v240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+v64-int32(1))), 0, 1))))
	if v240 == int32(47) {
		v254 = v63
		v255 = v226
		goto L76
	} else {
		goto L78
	}
L78:
	;
	if v63 == int32(0) {
		v613 = v58
		goto L17
	} else {
		goto L79
	}
L79:
	;
	v245 = int32(1)
	v246 = v63 - v245
	v250 = int32(47)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246+(v27+int32(4096)))), 0, 1))) = uint8(v250)
	v254 = v246
	v255 = v226 + v245
	goto L76
L80:
	;
	if v255 != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	base.MemoryCopy(m, v27+v64, v27+int32(4096)+v254, v255)
	goto L83
L82:
	;
	goto L83
L83:
	;
	v265 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+v256)), 0, 1))) = uint8(v265)
	v267 = v255 + v254
	v268 = int32(1)
	if v226 != int32(2) {
		v292 = v268
		goto L87
	} else {
		goto L88
	}
L84:
	;
	v355 = v73 + int32(1)
	if v355 == int32(40) {
		goto L122
	} else {
		goto L123
	}
L85:
	;
	if v226 != 0 {
		goto L119
	} else {
		goto L120
	}
L86:
	;
	v318 = v64
	goto L104
L87:
	;
	v296 = F_readlink(m, v27, v27+int32(4096), v267)
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L95
	} else {
		goto L96
	}
L88:
	;
	v273 = v267 + (v27 + int32(4096))
	v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273-int32(2))), 0, 1))))
	if v276 != int32(46) {
		v292 = v268
		goto L87
	} else {
		goto L89
	}
L89:
	;
	v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273-int32(1))), 0, 1))))
	if v281 != int32(46) {
		v292 = v268
		goto L87
	} else {
		goto L90
	}
L90:
	;
	if base.Ui32(v64) <= base.Ui32(v68*int32(3)) {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v565 = v267
	v568 = v256
	v570 = v66
	v572 = v68 + int32(1)
	goto L26
L92:
	;
	goto L93
L93:
	;
	v289 = int32(0)
	if v66 == v289 {
		goto L86
	} else {
		goto L94
	}
L94:
	;
	v292 = v289
	goto L87
L95:
	;
	return int32(0)
L96:
	;
	if v296 == v267 {
		v613 = v58
		goto L17
	} else {
		goto L97
	}
L97:
	;
	if v296 == int32(0) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))) = int32(44)
	v638 = int32(0)
	goto L5
L99:
	;
	goto L100
L100:
	;
	if int32(0) <= v296 {
		goto L84
	} else {
		goto L101
	}
L101:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	if v308 != int32(28) {
		goto L16
	} else {
		goto L102
	}
L102:
	;
	if v292 != 0 {
		goto L85
	} else {
		goto L103
	}
L103:
	;
	goto L86
L104:
	;
	v328 = int32(0)
	if v318 == v328 {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	if v333 == int32(0) {
		goto L110
	} else {
		goto L111
	}
L106:
	;
	v565 = v267
	v568 = int32(0)
	v570 = v328
	v572 = v68
	goto L26
L107:
	;
	goto L108
L108:
	;
	v333 = v318 - int32(1)
	v335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333+v27)), 0, 1))))
	if v335 != int32(47) {
		v318 = v333
		goto L104
	} else {
		goto L109
	}
L109:
	;
	goto L105
L110:
	;
	v565 = v267
	v568 = int32(1)
	v570 = v328
	v572 = v68
	goto L26
L111:
	;
	goto L112
L112:
	;
	v342 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))))
	if v342 == int32(47) {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v345 = int32(2)
	goto L115
L114:
	;
	v345 = v333
	goto L115
L115:
	;
	if v333 != int32(1) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v348 = v333
	goto L118
L117:
	;
	v348 = v345
	goto L118
L118:
	;
	v565 = v267
	v568 = v348
	v570 = v328
	v572 = v68
	goto L26
L119:
	;
	v349 = v256
	goto L121
L120:
	;
	v349 = v64
	goto L121
L121:
	;
	v353 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(4096)+v267)), 0, 1))))
	v565 = v267
	v568 = v349
	v570 = v353
	v572 = v68
	goto L26
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))) = int32(32)
	v638 = int32(0)
	goto L5
L123:
	;
	goto L124
L124:
	;
	v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+v296+int32(4095))), 0, 1))))
	if v364 == int32(47) {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v369 = v267
	goto L128
L126:
	;
	v407 = v267
	goto L127
L127:
	;
	v408 = v407 - v296
	if v296 == int32(0) {
		v63 = v408
		v73 = v355
		goto L24
	} else {
		goto L131
	}
L128:
	;
	v386 = v369 + int32(1)
	v387 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(4096)+v369)), 0, 1))))
	if v387 == int32(47) {
		v369 = v386
		goto L128
	} else {
		goto L130
	}
L129:
	;
	v407 = v386 - int32(1)
	goto L127
L130:
	;
	goto L129
L131:
	;
	v412 = v27 + int32(4096)
	base.MemoryCopy(m, v412+v408, v412, v296)
	v63 = v408
	v73 = v355
	goto L24
L132:
	;
	if v24 != 0 {
		goto L159
	} else {
		goto L160
	}
L133:
	;
	v427 = F_getcwd(m, v27+int32(4096), int32(4097))
	mBase = m.M
	v428 = m.ExcPending
	if v428 != 0 {
		goto L95
	} else {
		goto L134
	}
L134:
	;
	if v427 == int32(0) {
		v638 = v417
		goto L5
	} else {
		goto L135
	}
L135:
	;
	v433 = F_strlen(m, v27+int32(4096))
	mBase = m.M
	if v68 == int32(0) {
		goto L137
	} else {
		goto L138
	}
L136:
	;
	v510 = v64 - v502
	if v64 == v502 {
		v525 = v499
		goto L151
	} else {
		goto L152
	}
L137:
	;
	v499 = v433
	v502 = int32(0)
	goto L136
L138:
	;
	goto L139
L139:
	;
	v444 = v433
	v447 = int32(0)
	v449 = v68
	goto L140
L140:
	;
	v458 = v449 - int32(1)
	v463 = v444
	goto L143
L141:
	;
	v499 = v494
	v502 = v491
	goto L136
L142:
	;
	v489 = v447 + int32(2)
	if base.Ui32(v489) < base.Ui32(v64) {
		goto L147
	} else {
		goto L148
	}
L143:
	;
	if base.Ui32(v463) < base.Ui32(int32(2)) {
		v485 = base.B2i32(v444 != int32(0))
		goto L142
	} else {
		goto L145
	}
L144:
	;
	v485 = v477 + int32(1)
	goto L142
L145:
	;
	v477 = v463 - int32(1)
	v479 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463+(v27+int32(4095)))), 0, 1))))
	if v479 != int32(47) {
		v463 = v477
		goto L143
	} else {
		goto L146
	}
L146:
	;
	goto L144
L147:
	;
	v491 = v447 + int32(3)
	goto L149
L148:
	;
	v491 = v489
	goto L149
L149:
	;
	v494 = v485 - base.B2i32(base.Ui32(int32(1)) < base.Ui32(v463))
	if v458 != 0 {
		v444 = v494
		v447 = v491
		v449 = v458
		goto L140
	} else {
		goto L150
	}
L150:
	;
	goto L141
L151:
	;
	v526 = v510 + v525
	if base.Ui32(v526-int32(4095)) < base.Ui32(int32(-4096)) {
		v613 = v58
		goto L17
	} else {
		goto L154
	}
L152:
	;
	v515 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+v499+int32(4095))), 0, 1))))
	if v515 == int32(47) {
		v525 = v499
		goto L151
	} else {
		goto L153
	}
L153:
	;
	v521 = int32(47)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(4096)+v499)), 0, 1))) = uint8(v521)
	v525 = v499 + int32(1)
	goto L151
L154:
	;
	v532 = v510 + int32(1)
	if v532 != 0 {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	base.MemoryCopy(m, v27+v525, v27+v502, v532)
	goto L157
L156:
	;
	goto L157
L157:
	;
	if v525 == int32(0) {
		v546 = v526
		goto L132
	} else {
		goto L158
	}
L158:
	;
	base.MemoryCopy(m, v27, v27+int32(4096), v525)
	v546 = v526
	goto L132
L159:
	;
	v557 = v546 + int32(1)
	if v557 == int32(0) {
		goto L162
	} else {
		goto L163
	}
L160:
	;
	goto L161
L161:
	;
	v561 = F_strdup(m, v27)
	mBase = m.M
	v562 = m.ExcPending
	if v562 != 0 {
		goto L95
	} else {
		goto L165
	}
L162:
	;
	v638 = v24
	goto L5
L163:
	;
	goto L164
L164:
	;
	base.MemoryCopy(m, v24, v27, v557)
	v638 = v24
	goto L5
L165:
	;
	v638 = v561
	goto L5
L166:
	;
	v597 = v580 + int32(1)
	v598 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(4096)+v580)), 0, 1))))
	if v598 == int32(47) {
		v580 = v597
		goto L166
	} else {
		goto L168
	}
L167:
	;
	v63 = v597 - int32(1)
	v64 = v568
	v66 = v570
	v68 = v572
	goto L24
L168:
	;
	goto L167
L169:
	;
	goto L174
L170:
	;
	goto L171
L171:
	;
	v681 = m.G1
	v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 0, 4)))
	v683 = m.G1
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683+int32(368))), 0, 4)))
	goto L181
L172:
	;
	v702 = int32(0)
	goto L1
L173:
	;
	goto L172
L174:
	;
	v656 = l0
	v657 = v638
	v658 = int32(511)
	goto L177
L176:
	;
	v674 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 0, 1))) = uint8(v674)
	goto L173
L177:
	;
	v660 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656)), 0, 1))) = uint8(v660)
	if v660 == int32(0) {
		goto L173
	} else {
		goto L179
	}
L178:
	;
	goto L176
L179:
	;
	v664 = int32(1)
	v665 = v656 + v664
	v669 = v658 - v664
	if v669 != 0 {
		v656 = v665
		v657 = v657 + v664
		v658 = v669
		goto L177
	} else {
		goto L180
	}
L180:
	;
	goto L178
L181:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 0, 4))) = v682
	F_my_load_path(m, l0, l1, int32(0))
	mBase = m.M
	v690 = m.ExcPending
	if v690 != 0 {
		goto L95
	} else {
		goto L182
	}
L182:
	;
	v693 = m.G1
	v696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693+int32(368))), 0, 4)))
	goto L183
L183:
	;
	v697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 0, 4)))
	if v697 == int32(44) {
		goto L184
	} else {
		goto L185
	}
L184:
	;
	v700 = int32(1)
	goto L186
L185:
	;
	v700 = int32(-1)
	goto L186
L186:
	;
	v702 = v700
	goto L1
}
func F_my_scan_mb2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v56 int32
	_ = v56
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	if l3 == int32(2) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	v18 = m.T0[v17].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v10+int32(12), l1, l2)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v56 = int32(0)
	goto L3
L3:
	;
	m.G0 = v10 + int32(16)
	return v56
L4:
	;
	v56 = v48 - l1
	goto L3
L5:
	;
	return int32(0)
L6:
	;
	if v18 <= int32(0) {
		v48 = l1
		goto L4
	} else {
		goto L7
	}
L7:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	if v24 != int32(32) {
		v48 = l1
		goto L4
	} else {
		goto L8
	}
L8:
	;
	v30 = v18
	v31 = l1
	goto L9
L9:
	;
	v36 = v30 + v31
	v37 = m.T0[v17].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v10+int32(12), v36, l2)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L5
	} else {
		goto L11
	}
L10:
	;
	v48 = v36
	goto L4
L11:
	;
	if v37 <= int32(0) {
		v48 = v36
		goto L4
	} else {
		goto L12
	}
L12:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	if v41 == int32(32) {
		v30 = v37
		v31 = v36
		goto L9
	} else {
		goto L13
	}
L13:
	;
	goto L10
}
func F_my_scan_weight_utf8mb4_bin(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v59 int32
	_ = v59
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v100 int32
	_ = v100
	var v134 int32
	_ = v134
	if base.Ui32(l2) <= base.Ui32(l1) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(32)
		return int32(0)
	} else {
		v15 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
		v17 = v15 & int32(255)
		if v15 < int32(0) {
			if base.Ui32(v15) < base.Ui32(int32(-62)) {
				v134 = v17 | int32(16711680)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
				return int32(1)
			} else {
				v23 = l1 + int32(2)
				if base.Ui32(l2) < base.Ui32(v23) {
					v134 = v17 | int32(16711680)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
					return int32(1)
				} else {
					if base.Ui32(int32(-33)) < base.Ui32(v15) {
						v44 = l1 + int32(3)
						if base.Ui32(l2) < base.Ui32(v44) {
							v134 = v17 | int32(16711680)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
							return int32(1)
						} else {
							if base.Ui32(int32(-17)) < base.Ui32(v15) {
								if base.Ui32(l2) < base.Ui32(l1+int32(4)) {
									v134 = v17 | int32(16711680)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
									return int32(1)
								} else {
									if base.Ui32(int32(-12)) < base.Ui32(v15) {
										v134 = v17 | int32(16711680)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
										return int32(1)
									} else {
										v81 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
										if int32(-65) < v81 {
											v134 = v17 | int32(16711680)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
											return int32(1)
										} else {
											v84 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
											if int32(-65) < v84 {
												v134 = v17 | int32(16711680)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
												return int32(1)
											} else {
												v87 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
												if int32(-65) < v87 {
													v134 = v17 | int32(16711680)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
													return int32(1)
												} else {
													if base.B2i32(base.Ui32(v81) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v15) <= base.Ui32(int32(-16))) != 0 {
														v134 = v17 | int32(16711680)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
														return int32(1)
													} else {
														if base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v81))&base.B2i32(base.Ui32(int32(-12)) <= base.Ui32(v15)) != 0 {
															v134 = v17 | int32(16711680)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
															return int32(1)
														} else {
															v100 = int32(63)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v87&v100 | (v81&v100<<(uint(int32(12))%32) | v15&int32(7)<<(uint(int32(18))%32) | v84&v100<<(uint(int32(6))%32))
															return int32(4)
														}
													}
												}
											}
										}
									}
								}
							} else {
								v48 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
								if int32(-65) < v48 {
									if base.Ui32(l2) < base.Ui32(l1+int32(4)) {
										v134 = v17 | int32(16711680)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
										return int32(1)
									} else {
										if base.Ui32(int32(-12)) < base.Ui32(v15) {
											v134 = v17 | int32(16711680)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
											return int32(1)
										} else {
											v81 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
											if int32(-65) < v81 {
												v134 = v17 | int32(16711680)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
												return int32(1)
											} else {
												v84 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
												if int32(-65) < v84 {
													v134 = v17 | int32(16711680)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
													return int32(1)
												} else {
													v87 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
													if int32(-65) < v87 {
														v134 = v17 | int32(16711680)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
														return int32(1)
													} else {
														if base.B2i32(base.Ui32(v81) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v15) <= base.Ui32(int32(-16))) != 0 {
															v134 = v17 | int32(16711680)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
															return int32(1)
														} else {
															if base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v81))&base.B2i32(base.Ui32(int32(-12)) <= base.Ui32(v15)) != 0 {
																v134 = v17 | int32(16711680)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
																return int32(1)
															} else {
																v100 = int32(63)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v87&v100 | (v81&v100<<(uint(int32(12))%32) | v15&int32(7)<<(uint(int32(18))%32) | v84&v100<<(uint(int32(6))%32))
																return int32(4)
															}
														}
													}
												}
											}
										}
									}
								} else {
									v51 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
									if int32(-65) < v51 {
										if base.Ui32(l2) < base.Ui32(l1+int32(4)) {
											v134 = v17 | int32(16711680)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
											return int32(1)
										} else {
											if base.Ui32(int32(-12)) < base.Ui32(v15) {
												v134 = v17 | int32(16711680)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
												return int32(1)
											} else {
												v81 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
												if int32(-65) < v81 {
													v134 = v17 | int32(16711680)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
													return int32(1)
												} else {
													v84 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
													if int32(-65) < v84 {
														v134 = v17 | int32(16711680)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
														return int32(1)
													} else {
														v87 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
														if int32(-65) < v87 {
															v134 = v17 | int32(16711680)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
															return int32(1)
														} else {
															if base.B2i32(base.Ui32(v81) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v15) <= base.Ui32(int32(-16))) != 0 {
																v134 = v17 | int32(16711680)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
																return int32(1)
															} else {
																if base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v81))&base.B2i32(base.Ui32(int32(-12)) <= base.Ui32(v15)) != 0 {
																	v134 = v17 | int32(16711680)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
																	return int32(1)
																} else {
																	v100 = int32(63)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v87&v100 | (v81&v100<<(uint(int32(12))%32) | v15&int32(7)<<(uint(int32(18))%32) | v84&v100<<(uint(int32(6))%32))
																	return int32(4)
																}
															}
														}
													}
												}
											}
										}
									} else {
										if base.B2i32(base.Ui32(v48) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v15) <= base.Ui32(int32(-32))) != 0 {
											if base.Ui32(l2) < base.Ui32(l1+int32(4)) {
												v134 = v17 | int32(16711680)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
												return int32(1)
											} else {
												if base.Ui32(int32(-12)) < base.Ui32(v15) {
													v134 = v17 | int32(16711680)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
													return int32(1)
												} else {
													v81 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
													if int32(-65) < v81 {
														v134 = v17 | int32(16711680)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
														return int32(1)
													} else {
														v84 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
														if int32(-65) < v84 {
															v134 = v17 | int32(16711680)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
															return int32(1)
														} else {
															v87 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
															if int32(-65) < v87 {
																v134 = v17 | int32(16711680)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
																return int32(1)
															} else {
																if base.B2i32(base.Ui32(v81) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v15) <= base.Ui32(int32(-16))) != 0 {
																	v134 = v17 | int32(16711680)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
																	return int32(1)
																} else {
																	if base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v81))&base.B2i32(base.Ui32(int32(-12)) <= base.Ui32(v15)) != 0 {
																		v134 = v17 | int32(16711680)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
																		return int32(1)
																	} else {
																		v100 = int32(63)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v87&v100 | (v81&v100<<(uint(int32(12))%32) | v15&int32(7)<<(uint(int32(18))%32) | v84&v100<<(uint(int32(6))%32))
																		return int32(4)
																	}
																}
															}
														}
													}
												}
											}
										} else {
											v59 = int32(63)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v51&v59 | (v48&v59<<(uint(int32(6))%32) | v15&int32(15)<<(uint(int32(12))%32))
											return int32(3)
										}
									}
								}
							}
						}
					} else {
						v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
						v31 = (v27 ^ int32(-128)) & int32(255)
						if base.Ui32(int32(63)) < base.Ui32(v31) {
							v44 = l1 + int32(3)
							if base.Ui32(l2) < base.Ui32(v44) {
								v134 = v17 | int32(16711680)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
								return int32(1)
							} else {
								if base.Ui32(int32(-17)) < base.Ui32(v15) {
									if base.Ui32(l2) < base.Ui32(l1+int32(4)) {
										v134 = v17 | int32(16711680)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
										return int32(1)
									} else {
										if base.Ui32(int32(-12)) < base.Ui32(v15) {
											v134 = v17 | int32(16711680)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
											return int32(1)
										} else {
											v81 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
											if int32(-65) < v81 {
												v134 = v17 | int32(16711680)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
												return int32(1)
											} else {
												v84 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
												if int32(-65) < v84 {
													v134 = v17 | int32(16711680)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
													return int32(1)
												} else {
													v87 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
													if int32(-65) < v87 {
														v134 = v17 | int32(16711680)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
														return int32(1)
													} else {
														if base.B2i32(base.Ui32(v81) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v15) <= base.Ui32(int32(-16))) != 0 {
															v134 = v17 | int32(16711680)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
															return int32(1)
														} else {
															if base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v81))&base.B2i32(base.Ui32(int32(-12)) <= base.Ui32(v15)) != 0 {
																v134 = v17 | int32(16711680)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
																return int32(1)
															} else {
																v100 = int32(63)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v87&v100 | (v81&v100<<(uint(int32(12))%32) | v15&int32(7)<<(uint(int32(18))%32) | v84&v100<<(uint(int32(6))%32))
																return int32(4)
															}
														}
													}
												}
											}
										}
									}
								} else {
									v48 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
									if int32(-65) < v48 {
										if base.Ui32(l2) < base.Ui32(l1+int32(4)) {
											v134 = v17 | int32(16711680)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
											return int32(1)
										} else {
											if base.Ui32(int32(-12)) < base.Ui32(v15) {
												v134 = v17 | int32(16711680)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
												return int32(1)
											} else {
												v81 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
												if int32(-65) < v81 {
													v134 = v17 | int32(16711680)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
													return int32(1)
												} else {
													v84 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
													if int32(-65) < v84 {
														v134 = v17 | int32(16711680)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
														return int32(1)
													} else {
														v87 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
														if int32(-65) < v87 {
															v134 = v17 | int32(16711680)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
															return int32(1)
														} else {
															if base.B2i32(base.Ui32(v81) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v15) <= base.Ui32(int32(-16))) != 0 {
																v134 = v17 | int32(16711680)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
																return int32(1)
															} else {
																if base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v81))&base.B2i32(base.Ui32(int32(-12)) <= base.Ui32(v15)) != 0 {
																	v134 = v17 | int32(16711680)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
																	return int32(1)
																} else {
																	v100 = int32(63)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v87&v100 | (v81&v100<<(uint(int32(12))%32) | v15&int32(7)<<(uint(int32(18))%32) | v84&v100<<(uint(int32(6))%32))
																	return int32(4)
																}
															}
														}
													}
												}
											}
										}
									} else {
										v51 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
										if int32(-65) < v51 {
											if base.Ui32(l2) < base.Ui32(l1+int32(4)) {
												v134 = v17 | int32(16711680)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
												return int32(1)
											} else {
												if base.Ui32(int32(-12)) < base.Ui32(v15) {
													v134 = v17 | int32(16711680)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
													return int32(1)
												} else {
													v81 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
													if int32(-65) < v81 {
														v134 = v17 | int32(16711680)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
														return int32(1)
													} else {
														v84 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
														if int32(-65) < v84 {
															v134 = v17 | int32(16711680)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
															return int32(1)
														} else {
															v87 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
															if int32(-65) < v87 {
																v134 = v17 | int32(16711680)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
																return int32(1)
															} else {
																if base.B2i32(base.Ui32(v81) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v15) <= base.Ui32(int32(-16))) != 0 {
																	v134 = v17 | int32(16711680)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
																	return int32(1)
																} else {
																	if base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v81))&base.B2i32(base.Ui32(int32(-12)) <= base.Ui32(v15)) != 0 {
																		v134 = v17 | int32(16711680)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
																		return int32(1)
																	} else {
																		v100 = int32(63)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v87&v100 | (v81&v100<<(uint(int32(12))%32) | v15&int32(7)<<(uint(int32(18))%32) | v84&v100<<(uint(int32(6))%32))
																		return int32(4)
																	}
																}
															}
														}
													}
												}
											}
										} else {
											if base.B2i32(base.Ui32(v48) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v15) <= base.Ui32(int32(-32))) != 0 {
												if base.Ui32(l2) < base.Ui32(l1+int32(4)) {
													v134 = v17 | int32(16711680)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
													return int32(1)
												} else {
													if base.Ui32(int32(-12)) < base.Ui32(v15) {
														v134 = v17 | int32(16711680)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
														return int32(1)
													} else {
														v81 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
														if int32(-65) < v81 {
															v134 = v17 | int32(16711680)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
															return int32(1)
														} else {
															v84 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
															if int32(-65) < v84 {
																v134 = v17 | int32(16711680)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
																return int32(1)
															} else {
																v87 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
																if int32(-65) < v87 {
																	v134 = v17 | int32(16711680)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
																	return int32(1)
																} else {
																	if base.B2i32(base.Ui32(v81) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v15) <= base.Ui32(int32(-16))) != 0 {
																		v134 = v17 | int32(16711680)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
																		return int32(1)
																	} else {
																		if base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v81))&base.B2i32(base.Ui32(int32(-12)) <= base.Ui32(v15)) != 0 {
																			v134 = v17 | int32(16711680)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
																			return int32(1)
																		} else {
																			v100 = int32(63)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v87&v100 | (v81&v100<<(uint(int32(12))%32) | v15&int32(7)<<(uint(int32(18))%32) | v84&v100<<(uint(int32(6))%32))
																			return int32(4)
																		}
																	}
																}
															}
														}
													}
												}
											} else {
												v59 = int32(63)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v51&v59 | (v48&v59<<(uint(int32(6))%32) | v15&int32(15)<<(uint(int32(12))%32))
												return int32(3)
											}
										}
									}
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17<<(uint(int32(6))%32)&int32(1984) | v31
							return int32(2)
						}
					}
				}
			}
		} else {
			v134 = v17
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134
			return int32(1)
		}
	}
}
func F_my_sha224_multi(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v84 int32
	_ = v84
	var v96 int32
	_ = v96
	var v108 int32
	_ = v108
	var v120 int32
	_ = v120
	var v132 int32
	_ = v132
	var v142 int32
	_ = v142
	var v145 int64
	_ = v145
	var v147 int32
	_ = v147
	var v148, v148__h uint64
	_, _ = v148, v148__h
	var v156, v156__h uint64
	_, _ = v156, v156__h
	var v159, v159__h uint64
	_, _ = v159, v159__h
	v5 = m.G0
	v7 = v5 - int32(128)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 4))) = l1
	v11 = v7 + int32(12)
	if v11 == int32(0) {
	} else {
		v15, v15__h = 0x68581511ffc00b31, 0xbefa4fa464f98fa7
		base.Simd_p_v128_store(m, v11, int32(16), v15, v15__h)
		v18, v18__h = 0x367cd507c1059ed8, 0xf70e59393070dd17
		base.Simd_p_v128_store(m, v11, int32(0), v18, v18__h)
		v21, v21__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v11, int32(96), v21, v21__h)
	}
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 4))) = v26 + int32(4)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	if v30 != 0 {
		v32 = v26
		v34 = v30
		for {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 4))) = v32 + int32(8)
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
			v41 = F_wc_Sha256Update(m, v7+int32(12), v34, v40)
			mBase = m.M
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 4))) = v42 + int32(4)
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
			if v46 != 0 {
				v32 = v42
				v34 = v46
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	v52 = v7 + int32(12)
	if v52 == int32(0) {
	} else {
		if l0 == int32(0) {
		} else {
			v59 = F_Sha256Final(m, v52)
			mBase = m.M
			if v59 != 0 {
			} else {
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
				v61 = int32(16)
				v64 = int32(-16711936)
				v66 = int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = int32(base.Ui32((v60^base.I32_rotr(v60, v61))&v64)>>(uint(v66)%32)) ^ base.I32_rotr(v60, v66)
				v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4))) = int32(base.Ui32((v72^base.I32_rotr(v72, v61))&v64)>>(uint(v66)%32)) ^ base.I32_rotr(v72, v66)
				v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4))) = int32(base.Ui32((v84^base.I32_rotr(v84, v61))&v64)>>(uint(v66)%32)) ^ base.I32_rotr(v84, v66)
				v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 12, 4))) = int32(base.Ui32((v96^base.I32_rotr(v96, v61))&v64)>>(uint(v66)%32)) ^ base.I32_rotr(v96, v66)
				v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 4))) = int32(base.Ui32((v108^base.I32_rotr(v108, v61))&v64)>>(uint(v66)%32)) ^ base.I32_rotr(v108, v66)
				v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 20, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 20, 4))) = int32(base.Ui32((v120^base.I32_rotr(v120, v61))&v64)>>(uint(v66)%32)) ^ base.I32_rotr(v120, v66)
				v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 24, 4)))
				v142 = int32(base.Ui32((v132^base.I32_rotr(v132, v61))&v64)>>(uint(v66)%32)) ^ base.I32_rotr(v132, v66)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 24, 4))) = v142
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v142
				v145 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v145
				v147 = int32(0)
				base.Simd_p_fx0(m, v52, l0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 104, 4))) = v147
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 96, 8))) = int64(0)
				v156, v156__h = 0x367cd507c1059ed8, 0xf70e59393070dd17
				base.Simd_p_v128_store(m, v52, v147, v156, v156__h)
				v159, v159__h = 0x68581511ffc00b31, 0xbefa4fa464f98fa7
				base.Simd_p_v128_store(m, v52, v61, v159, v159__h)
			}
		}
	}
	m.G0 = v7 + int32(128)
	return
}
func F_my_strtoll10_8bit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v128 int32
	_ = v128
	var v136 int32
	_ = v136
	var v143 int32
	_ = v143
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v193 int32
	_ = v193
	var v204 int32
	_ = v204
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v326 int64
	_ = v326
	var v329 int64
	_ = v329
	var v335 int64
	_ = v335
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v369 int32
	_ = v369
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v411 int64
	_ = v411
	var v419 int64
	_ = v419
	var v425 int64
	_ = v425
	var v438 int64
	_ = v438
	var v447 int64
	_ = v447
	var v459 int64
	_ = v459
	var v461 int32
	_ = v461
	var v494 int64
	_ = v494
	v17 = m.G0
	v19 = v17 - int32(16)
	if l2 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	return v494
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(33)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 4))) = l1
	v494 = int64(0)
	goto L1
L3:
	;
	if v121&int32(255) == int32(45) {
		goto L22
	} else {
		goto L23
	}
L4:
	;
	v114 = v19 + int32(12)
	v116 = v36
	v118 = v38
	v121 = v41
	v128 = v36 + int32(65535)
	goto L3
L5:
	;
	v23 = v19 + int32(12)
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v24 == int32(0) {
		v461 = v23
		goto L2
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if base.Ui32(v61) <= base.Ui32(l1) {
		v95 = l1
		goto L13
	} else {
		goto L14
	}
L8:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v36 = l1
	v38 = l1 + int32(65535)
	v41 = v24
	goto L9
L9:
	;
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(1)+v41&int32(255))), 0, 1))))
	if v51&int32(8) == int32(0) {
		goto L4
	} else {
		goto L11
	}
L10:
	;
	v461 = v23
	goto L2
L11:
	;
	v56 = int32(1)
	v59 = v36 + v56
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
	if v60 != 0 {
		v36 = v59
		v38 = v38 + v56
		v41 = v60
		goto L9
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	if v95 == v61 {
		v461 = l2
		goto L2
	} else {
		goto L19
	}
L14:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v70 = l1
	goto L15
L15:
	;
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))))
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(1)+v82)), 0, 1))))
	if v84&int32(8) == int32(0) {
		v95 = v70
		goto L13
	} else {
		goto L17
	}
L16:
	;
	v95 = v61
	goto L13
L17:
	;
	v90 = v70 + int32(1)
	if v90 != v61 {
		v70 = v90
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 1))))
	v114 = l2
	v116 = v95
	v118 = v61
	v121 = v108
	v128 = v61
	goto L3
L20:
	;
	if v162&int32(255) == int32(48) {
		goto L35
	} else {
		goto L36
	}
L21:
	;
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 1))))
	v161 = v155
	v162 = v160
	v163 = v157
	v164 = v159
	v165 = v158
	goto L20
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(-1)
	v136 = v116 + int32(1)
	if v136 == v128 {
		v461 = v114
		goto L2
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(0)
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 1))))
	if v143 != int32(43) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v155 = v136
	v157 = int32(368547758)
	v158 = int32(8)
	v159 = int32(92233720)
	goto L21
L26:
	;
	v161 = v116
	v162 = v143
	v163 = int32(737095516)
	v164 = int32(184467440)
	v165 = int32(15)
	goto L20
L27:
	;
	goto L28
L28:
	;
	v150 = v116 + int32(1)
	if v150 == v128 {
		v461 = v114
		goto L2
	} else {
		goto L29
	}
L29:
	;
	v155 = v150
	v157 = int32(737095516)
	v158 = int32(15)
	v159 = int32(184467440)
	goto L21
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(34)
	if v121&int32(255) == int32(45) {
		goto L96
	} else {
		goto L97
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4))) = v345
	v438 = base.I64_extend_i32_u(v309)*int64(10) + base.I64_extend_i32_u(v266)*int64(10000000000) + base.I64_extend_i32_u(v338)&int64(255)
	if v121&int32(255) == int32(45) {
		goto L92
	} else {
		goto L93
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4))) = v312
	v419 = base.I64_extend_i32_u(v309) + base.I64_extend_i32_u(v266)*int64(1000000000)
	if v121&int32(255) == int32(45) {
		goto L89
	} else {
		goto L90
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4))) = v392
	if v121&int32(255) == int32(45) {
		goto L86
	} else {
		goto L87
	}
L34:
	;
	if base.Ui32(v128) < base.Ui32(v215) {
		goto L46
	} else {
		goto L47
	}
L35:
	;
	v170 = int32(0)
	if v161+int32(1) == v128 {
		v391 = v170
		v392 = v118
		goto L33
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v204 = v162 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v204&int32(255)) {
		v461 = v114
		goto L2
	} else {
		goto L45
	}
L38:
	;
	v176 = v161 + int32(10)
	goto L39
L39:
	;
	v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176-int32(9))), 0, 1))))
	if v193 == int32(48) {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v215 = v176
	v219 = v170
	v230 = v176 - int32(9)
	goto L34
L41:
	;
	if v176-int32(8) != v128 {
		v176 = v176 + int32(1)
		goto L39
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	goto L40
L44:
	;
	v391 = v170
	v392 = v118
	goto L33
L45:
	;
	v215 = v161 + int32(9)
	v219 = v204 & int32(255)
	v230 = v161 + int32(1)
	goto L34
L46:
	;
	v232 = v128
	goto L48
L47:
	;
	v232 = v215
	goto L48
L48:
	;
	if v230 != v232 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v238 = v219
	v239 = v230
	goto L52
L50:
	;
	v266 = v219
	v267 = v230
	goto L51
L51:
	;
	if v267 == v128 {
		v391 = v266
		v392 = v267
		goto L33
	} else {
		goto L56
	}
L52:
	;
	v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 1))))
	v253 = (v249 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v253) {
		v391 = v238
		v392 = v239
		goto L33
	} else {
		goto L54
	}
L53:
	;
	v266 = v258
	v267 = v260
	goto L51
L54:
	;
	v258 = v238*int32(10) + v253
	v260 = v239 + int32(1)
	if v260 != v232 {
		v238 = v258
		v239 = v260
		goto L52
	} else {
		goto L55
	}
L55:
	;
	goto L53
L56:
	;
	v279 = v267 + int32(9)
	if base.Ui32(v128) < base.Ui32(v279) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v281 = v128
	goto L59
L58:
	;
	v281 = v279
	goto L59
L59:
	;
	v282 = int32(0)
	v287 = v282
	v291 = v282
	goto L62
L60:
	;
	v336 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 1))))
	v338 = v336 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v338&int32(255)) {
		goto L32
	} else {
		goto L71
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4))) = v317
	v326 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v317-v267)<<(uint(int32(2))%32))), 8963936, 4))))
	v329 = base.I64_extend_i32_u(v319) + v326*base.I64_extend_i32_u(v266)
	if v121&int32(255) == int32(45) {
		goto L68
	} else {
		goto L69
	}
L62:
	;
	v299 = v287 + v267
	v300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 1))))
	v304 = (v300 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v304) {
		v317 = v299
		v319 = v291
		goto L61
	} else {
		goto L64
	}
L63:
	;
	if v128 != v281 {
		goto L60
	} else {
		goto L66
	}
L64:
	;
	v309 = v291*int32(10) + v304
	v311 = v287 + int32(1)
	v312 = v267 + v311
	if v312 != v281 {
		v287 = v311
		v291 = v309
		goto L62
	} else {
		goto L65
	}
L65:
	;
	goto L63
L66:
	;
	if v311 == int32(9) {
		goto L32
	} else {
		goto L67
	}
L67:
	;
	v317 = v312
	v319 = v309
	goto L61
L68:
	;
	v335 = int64(0) - v329
	goto L70
L69:
	;
	v335 = v329
	goto L70
L70:
	;
	v494 = v335
	goto L1
L71:
	;
	v343 = v311 + v267
	v345 = v343 + int32(1)
	if v345 == v128 {
		goto L31
	} else {
		goto L72
	}
L72:
	;
	v347 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 1))))
	v349 = v347 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v349&int32(255)) {
		goto L31
	} else {
		goto L73
	}
L73:
	;
	v355 = v343 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4))) = v355
	if v355 != v128 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	v369 = v349 + v338*int32(10)
	if v266 != v164 {
		goto L81
	} else {
		goto L82
	}
L75:
	;
	v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 1))))
	if base.Ui32((v358-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		goto L30
	} else {
		goto L78
	}
L76:
	;
	goto L77
L77:
	;
	if base.Ui32(v164) < base.Ui32(v266) {
		goto L30
	} else {
		goto L80
	}
L78:
	;
	if base.Ui32(v266) <= base.Ui32(v164) {
		goto L74
	} else {
		goto L79
	}
L79:
	;
	goto L30
L80:
	;
	goto L74
L81:
	;
	v494 = base.I64_extend_i32_u(v309)*int64(100) + base.I64_extend_i32_u(v266)*int64(100000000000) + base.I64_extend_i32_u(v369)&int64(255)
	goto L1
L82:
	;
	if base.Ui32(v163) < base.Ui32(v309) {
		goto L30
	} else {
		goto L83
	}
L83:
	;
	if v309 != v163 {
		goto L81
	} else {
		goto L84
	}
L84:
	;
	if base.Ui32(v165) < base.Ui32(v369&int32(255)) {
		goto L30
	} else {
		goto L85
	}
L85:
	;
	goto L81
L86:
	;
	v411 = base.I64_extend_i32_s(int32(0) - v391)
	goto L88
L87:
	;
	v411 = base.I64_extend_i32_u(v391)
	goto L88
L88:
	;
	v494 = v411
	goto L1
L89:
	;
	v425 = int64(0) - v419
	goto L91
L90:
	;
	v425 = v419
	goto L91
L91:
	;
	v494 = v425
	goto L1
L92:
	;
	if base.Ui64(int64(-9223372036854775807-1)) < base.Ui64(v438) {
		goto L30
	} else {
		goto L95
	}
L93:
	;
	v447 = v438
	goto L94
L94:
	;
	v494 = v447
	goto L1
L95:
	;
	v447 = int64(0) - v438
	goto L94
L96:
	;
	v459 = int64(-9223372036854775807 - 1)
	goto L98
L97:
	;
	v459 = int64(-1)
	goto L98
L98:
	;
	v494 = v459
	goto L1
}
func F_my_strtoll10_mb2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	mBase := m.M
	_ = mBase
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v203 int32
	_ = v203
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v282 int32
	_ = v282
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v307 int64
	_ = v307
	var v310 int64
	_ = v310
	var v314 int64
	_ = v314
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v363 int32
	_ = v363
	var v384 int64
	_ = v384
	var v388 int64
	_ = v388
	var v400 int64
	_ = v400
	var v417 int64
	_ = v417
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v446 int64
	_ = v446
	var v491 int64
	_ = v491
	v21 = m.G0
	v23 = v21 - int32(16)
	m.G0 = v23
	if l2 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v23 + int32(16)
	return v491
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(33)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l1
	v491 = int64(0)
	goto L1
L3:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v32 = base.I32_div_s(v29-l1, int32(2))
	v35 = l1 + v32<<(uint(int32(1))%32)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 20, 4)))
	v38 = m.T0[v37].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v23+int32(12), l1, v35)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int64(0)
L5:
	;
	if v38 <= int32(0) {
		goto L2
	} else {
		goto L6
	}
L6:
	;
	v48 = l1
	v53 = v38
	goto L7
L7:
	;
	v64 = v48 + v53
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	if base.B2i32(v65 != int32(32))&base.B2i32(v65 != int32(9)) != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	if v65 == int32(45) {
		goto L14
	} else {
		goto L15
	}
L9:
	;
	goto L8
L10:
	;
	v73 = m.T0[v37].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v23+int32(12), v64, v35)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L4
	} else {
		goto L11
	}
L11:
	;
	if int32(0) < v73 {
		v48 = v64
		v53 = v73
		goto L7
	} else {
		goto L12
	}
L12:
	;
	goto L2
L13:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	if v110 == int32(48) {
		goto L24
	} else {
		goto L25
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(-1)
	v83 = m.T0[v37].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v23+int32(12), v64, v35)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L4
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(0)
	v93 = int32(15)
	v94 = int32(737095516)
	v95 = int32(184467440)
	if v65 != int32(43) {
		v105 = v64
		v107 = v95
		v108 = v93
		v109 = v94
		goto L13
	} else {
		goto L19
	}
L17:
	;
	if v83 <= int32(0) {
		goto L2
	} else {
		goto L18
	}
L18:
	;
	v105 = v64 + v83
	v107 = int32(92233720)
	v108 = int32(8)
	v109 = int32(368547758)
	goto L13
L19:
	;
	v100 = m.T0[v37].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v23+int32(12), v64, v35)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L4
	} else {
		goto L20
	}
L20:
	;
	if v100 <= int32(0) {
		goto L2
	} else {
		goto L21
	}
L21:
	;
	v105 = v64 + v100
	v107 = v95
	v108 = v93
	v109 = v94
	goto L13
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v424
	if v65 == int32(45) {
		goto L100
	} else {
		goto L101
	}
L23:
	;
	if base.Ui32(v35) < base.Ui32(v174) {
		goto L38
	} else {
		goto L39
	}
L24:
	;
	v113 = int32(0)
	if v105 == v35 {
		v424 = v35
		v426 = v113
		goto L22
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v149 = v110 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v149) {
		goto L2
	} else {
		goto L36
	}
L27:
	;
	v119 = v105
	goto L28
L28:
	;
	v137 = m.T0[v37].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v23+int32(12), v119, v35)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L4
	} else {
		goto L30
	}
L29:
	;
	v158 = v119
	v161 = v113
	v174 = v119 + int32(18)
	goto L23
L30:
	;
	if v137 <= int32(0) {
		goto L2
	} else {
		goto L31
	}
L31:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	if v141 == int32(48) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v144 = v119 + v137
	if v144 != v35 {
		v119 = v144
		goto L28
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	goto L29
L35:
	;
	v424 = v35
	v426 = v113
	goto L22
L36:
	;
	v158 = v105
	v161 = v149
	v174 = v105 + int32(16)
	goto L23
L37:
	;
	v424 = v187
	v426 = v190
	goto L22
L38:
	;
	v178 = v35
	goto L40
L39:
	;
	v178 = v174
	goto L40
L40:
	;
	v179 = m.T0[v37].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v23+int32(12), v158, v178)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L4
	} else {
		goto L41
	}
L41:
	;
	if int32(0) < v179 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v187 = v158
	v190 = v161
	v191 = v179
	goto L45
L43:
	;
	v226 = v158
	v229 = v161
	goto L44
L44:
	;
	if v226 == v35 {
		v424 = v35
		v426 = v229
		goto L22
	} else {
		goto L51
	}
L45:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	if base.Ui32(int32(57)) < base.Ui32(v203) {
		goto L37
	} else {
		goto L47
	}
L46:
	;
	v226 = v217
	v229 = v214
	goto L44
L47:
	;
	v209 = (v203 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v209) {
		goto L37
	} else {
		goto L48
	}
L48:
	;
	v214 = v190*int32(10) + v209
	v217 = v187 + v191
	v218 = m.T0[v37].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v23+int32(12), v217, v178)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L4
	} else {
		goto L49
	}
L49:
	;
	if int32(0) < v218 {
		v187 = v217
		v190 = v214
		v191 = v218
		goto L45
	} else {
		goto L50
	}
L50:
	;
	goto L46
L51:
	;
	v244 = v226 + int32(18)
	if base.Ui32(v35) < base.Ui32(v244) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v246 = v35
	goto L54
L53:
	;
	v246 = v244
	goto L54
L54:
	;
	v247 = int32(0)
	v257 = v247
	v259 = v247
	goto L60
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(34)
	if v65 == int32(45) {
		goto L97
	} else {
		goto L98
	}
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v326
	v400 = base.I64_extend_i32_u(v323) + (base.I64_extend_i32_u(v287)*int64(10) + base.I64_extend_i32_u(v229)*int64(10000000000))
	if v65 != int32(45) {
		v491 = v400
		goto L1
	} else {
		goto L95
	}
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v289
	v384 = base.I64_extend_i32_u(v287) + base.I64_extend_i32_u(v229)*int64(1000000000)
	if v65 == int32(45) {
		goto L92
	} else {
		goto L93
	}
L58:
	;
	v317 = m.T0[v37].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v23+int32(12), v289, v35)
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L4
	} else {
		goto L72
	}
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v297
	v307 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v297-v226)<<(uint(int32(1))%32)&int32(-4))), 9692624, 4))))
	v310 = base.I64_extend_i32_u(v295) + v307*base.I64_extend_i32_u(v229)
	if v65 == int32(45) {
		goto L69
	} else {
		goto L70
	}
L60:
	;
	v271 = v226 + v257
	v272 = m.T0[v37].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v23+int32(12), v271, v35)
	mBase = m.M
	v273 = m.ExcPending
	if v273 != 0 {
		goto L4
	} else {
		goto L62
	}
L61:
	;
	if v35 != v246 {
		goto L58
	} else {
		goto L67
	}
L62:
	;
	if v272 <= int32(0) {
		goto L2
	} else {
		goto L63
	}
L63:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	if base.Ui32(int32(57)) < base.Ui32(v276) {
		v295 = v259
		v297 = v271
		goto L59
	} else {
		goto L64
	}
L64:
	;
	v282 = (v276 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v282) {
		v295 = v259
		v297 = v271
		goto L59
	} else {
		goto L65
	}
L65:
	;
	v287 = v259*int32(10) + v282
	v288 = v257 + v272
	v289 = v226 + v288
	if v289 != v246 {
		v257 = v288
		v259 = v287
		goto L60
	} else {
		goto L66
	}
L66:
	;
	goto L61
L67:
	;
	if v288 == int32(18) {
		goto L57
	} else {
		goto L68
	}
L68:
	;
	v295 = v287
	v297 = v35
	goto L59
L69:
	;
	v314 = int64(0) - v310
	goto L71
L70:
	;
	v314 = v310
	goto L71
L71:
	;
	v491 = v314
	goto L1
L72:
	;
	if v317 <= int32(0) {
		goto L2
	} else {
		goto L73
	}
L73:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	v323 = v321 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v323) {
		goto L57
	} else {
		goto L74
	}
L74:
	;
	v326 = v317 + v289
	if v326 == v35 {
		goto L56
	} else {
		goto L75
	}
L75:
	;
	v330 = m.T0[v37].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v23+int32(12), v326, v35)
	mBase = m.M
	v331 = m.ExcPending
	if v331 != 0 {
		goto L4
	} else {
		goto L76
	}
L76:
	;
	if v330 <= int32(0) {
		goto L2
	} else {
		goto L77
	}
L77:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	if base.Ui32(int32(57)) < base.Ui32(v334) {
		goto L56
	} else {
		goto L78
	}
L78:
	;
	v340 = (v334 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v340) {
		goto L56
	} else {
		goto L79
	}
L79:
	;
	v343 = v326 + v330
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v343
	if v343 == v35 {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	v363 = v323*int32(10) + v340
	if v229 != v107 {
		goto L88
	} else {
		goto L89
	}
L81:
	;
	if base.Ui32(v107) < base.Ui32(v229) {
		goto L55
	} else {
		goto L87
	}
L82:
	;
	v348 = m.T0[v37].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v23+int32(12), v343, v35)
	mBase = m.M
	v349 = m.ExcPending
	if v349 != 0 {
		goto L4
	} else {
		goto L83
	}
L83:
	;
	if v348 <= int32(0) {
		goto L81
	} else {
		goto L84
	}
L84:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	if base.Ui32((v352+int32(208))&int32(254)) < base.Ui32(int32(10)) {
		goto L55
	} else {
		goto L85
	}
L85:
	;
	if base.Ui32(v229) <= base.Ui32(v107) {
		goto L80
	} else {
		goto L86
	}
L86:
	;
	goto L55
L87:
	;
	goto L80
L88:
	;
	v491 = base.I64_extend_i32_u(v363) + (base.I64_extend_i32_u(v287)*int64(100) + base.I64_extend_i32_u(v229)*int64(100000000000))
	goto L1
L89:
	;
	if base.Ui32(v287) < base.Ui32(v109) {
		goto L88
	} else {
		goto L90
	}
L90:
	;
	if base.Ui32(v108) < base.Ui32(v363) {
		goto L55
	} else {
		goto L91
	}
L91:
	;
	goto L88
L92:
	;
	v388 = int64(0) - v384
	goto L94
L93:
	;
	v388 = v384
	goto L94
L94:
	;
	v491 = v388
	goto L1
L95:
	;
	if base.Ui64(int64(-9223372036854775807-1)) < base.Ui64(v400) {
		goto L55
	} else {
		goto L96
	}
L96:
	;
	v491 = int64(0) - v400
	goto L1
L97:
	;
	v417 = int64(-9223372036854775807 - 1)
	goto L99
L98:
	;
	v417 = int64(-1)
	goto L99
L99:
	;
	v491 = v417
	goto L1
L100:
	;
	v446 = base.I64_extend_i32_s(int32(0) - v426)
	goto L102
L101:
	;
	v446 = base.I64_extend_i32_u(v426)
	goto L102
L102:
	;
	v491 = v446
	goto L1
}
func F_my_strxfrm_pad_unicode_be2(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	if base.Ui32(l0) < base.Ui32(l1) {
		v8 = l0
		for {
			v10 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))) = uint8(v10)
			v13 = v8 + int32(1)
			if base.Ui32(v13) < base.Ui32(l1) {
				v15 = int32(32)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1, 1))) = uint8(v15)
				v19 = v8 + int32(2)
			} else {
				v19 = v13
			}
			if base.Ui32(v19) < base.Ui32(l1) {
				v8 = v19
				continue
			} else {
				break
			}
			break
		}
		v24 = v19
	} else {
		v24 = l0
	}
	return v24 - l0
}
func F_my_tmpdir(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v5 == int32(0) {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		return v9
	} else {
		v12 = l0 + int32(40)
		v13 = F___pthread_mutex_lock(m, v12)
		mBase = m.M
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+v15<<(uint(int32(2))%32))), 0, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
		if v15 != v23 {
			v25 = v15 + int32(1)
		} else {
			v25 = int32(0)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v25
		v27 = F___pthread_mutex_unlock(m, v12)
		mBase = m.M
		return v19
	}
}
func F_my_uni_ucs2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
		return int32(-102)
	} else {
		if base.Ui32(int32(65535)) < base.Ui32(l1) {
			return int32(0)
		} else {
			v14 = int32(8)
			v20 = l1<<(uint(v14)%32) | int32(base.Ui32(l1&int32(65280))>>(uint(v14)%32))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v20)
			return int32(2)
		}
	}
}
func F_my_utf8mb3_uni(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v56 int32
	_ = v56
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	v5 = int32(0)
	if base.Ui32(l3) <= base.Ui32(l2) {
		return int32(-101)
	} else {
		v10 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v12 = v10 & int32(255)
		if int32(0) <= v10 {
			v71 = v12
			v72 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v71
			v77 = v72
			return v77
		} else {
			if base.Ui32(v10) < base.Ui32(int32(-62)) {
				v77 = v5
				return v77
			} else {
				if base.Ui32(v10) <= base.Ui32(int32(-33)) {
					if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
						return int32(-102)
					} else {
						v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
						v29 = (v25 ^ int32(-128)) & int32(255)
						if base.Ui32(int32(63)) < base.Ui32(v29) {
							v77 = v5
						} else {
							v71 = v12<<(uint(int32(6))%32)&int32(1984) | v29
							v72 = int32(2)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v71
							v77 = v72
						}
						return v77
					}
				} else {
					if base.Ui32(int32(-17)) < base.Ui32(v10) {
						v77 = v5
						return v77
					} else {
						if base.Ui32(l3) < base.Ui32(l2+int32(3)) {
							return int32(-103)
						} else {
							v45 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
							if int32(-65) < v45 {
								v77 = v5
							} else {
								v48 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
								if int32(-65) < v48 {
									v77 = v5
								} else {
									if base.B2i32(v10 == int32(-32))&base.B2i32(base.Ui32(v45) < base.Ui32(int32(-96))) != 0 {
										v77 = v5
									} else {
										v56 = int32(63)
										v71 = v48&v56 | (v12<<(uint(int32(12))%32)&int32(61440) | v45&v56<<(uint(int32(6))%32))
										v72 = int32(3)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v71
										v77 = v72
									}
								}
							}
							return v77
						}
					}
				}
			}
		}
	}
}
func F_my_uuid_init(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int64
	_ = v21
	var v22 int64
	_ = v22
	var v32 int32
	_ = v32
	var v34 int64
	_ = v34
	var v36 int64
	_ = v36
	var v37 int64
	_ = v37
	var v38 int64
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int64
	_ = v45
	var v49 int64
	_ = v49
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v85 float64
	_ = v85
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v110 float64
	_ = v110
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v135 float64
	_ = v135
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v160 float64
	_ = v160
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v185 float64
	_ = v185
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v207 int32
	_ = v207
	var v210 float64
	_ = v210
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v246 int32
	_ = v246
	var v249 float64
	_ = v249
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v271 int64
	_ = v271
	var v272 int64
	_ = v272
	var v279 int64
	_ = v279
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v292 int64
	_ = v292
	var v293 int64
	_ = v293
	var v301 int64
	_ = v301
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v319 int64
	_ = v319
	var v322 int32
	_ = v322
	var v327 int64
	_ = v327
	var v331 int64
	_ = v331
	var v335 int64
	_ = v335
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18999080, 0, 1))))
	if v6 == int32(0) {
		v10 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18999080, 0, 1))) = uint8(v10)
		v15 = m.G0
		v16 = int32(16)
		v17 = v15 - v16
		m.G0 = v17
		v20 = F___clock_gettime(m, v10, v17)
		mBase = m.M
		v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8)))
		v22 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))))
		m.G0 = v17 + v16
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999096, 0, 4))) = int32(0)
		v32 = int32(18999104)
		v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999088, 0, 8)))
		v36 = base.I64_div_u_s(v22+v21*int64(1000000000), int64(100))
		v37 = v34 + v36
		v38 = int64(1)
		v40 = base.I32_wrap_i64(int64(base.Ui64(v37) >> (uint(v38) % 64)))
		v43 = int32(18999064)
		v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999064, 0, 8)))
		v49 = v45*int64(6364136223846793005) + v38
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999064, 0, 8))) = v49
		v54 = base.I32_wrap_i64(v37)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 16, 8))) = int64(4742290407612743680)
		v58 = int32(1073741823)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 8, 4))) = v58
		v61 = base.I32_rem_u_s(base.I32_wrap_i64(int64(base.Ui64(v49)>>(uint(int64(33))%64)))+v54, v58)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 4, 4))) = v61
		v64 = base.I32_rem_u_s(l1+v40, v58)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 0, 4))) = v64
		v67 = int32(18999104)
		v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 4, 4)))
		v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 0, 4)))
		v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 8, 4)))
		v77 = base.I32_rem_u_s(v71+v72*int32(3), v76)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 0, 4))) = v77
		v82 = base.I32_rem_u_s(v77+v71+int32(33), v76)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 4, 4))) = v82
		v85 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 16, 8)))
		v89 = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_div(base.F64_convert_i32_u(v77), v85), float64(255)))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18999074, 0, 1))) = uint8(v89)
		v92 = int32(18999104)
		v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 4, 4)))
		v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 0, 4)))
		v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 8, 4)))
		v102 = base.I32_rem_u_s(v96+v97*int32(3), v101)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 0, 4))) = v102
		v107 = base.I32_rem_u_s(v102+v96+int32(33), v101)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 4, 4))) = v107
		v110 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 16, 8)))
		v114 = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_div(base.F64_convert_i32_u(v102), v110), float64(255)))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18999075, 0, 1))) = uint8(v114)
		v117 = int32(18999104)
		v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 4, 4)))
		v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 0, 4)))
		v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 8, 4)))
		v127 = base.I32_rem_u_s(v121+v122*int32(3), v126)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 0, 4))) = v127
		v132 = base.I32_rem_u_s(v127+v121+int32(33), v126)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 4, 4))) = v132
		v135 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 16, 8)))
		v139 = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_div(base.F64_convert_i32_u(v127), v135), float64(255)))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18999076, 0, 1))) = uint8(v139)
		v142 = int32(18999104)
		v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 4, 4)))
		v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 0, 4)))
		v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 8, 4)))
		v152 = base.I32_rem_u_s(v146+v147*int32(3), v151)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 0, 4))) = v152
		v157 = base.I32_rem_u_s(v152+v146+int32(33), v151)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 4, 4))) = v157
		v160 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 16, 8)))
		v164 = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_div(base.F64_convert_i32_u(v152), v160), float64(255)))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18999077, 0, 1))) = uint8(v164)
		v167 = int32(18999104)
		v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 4, 4)))
		v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 0, 4)))
		v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 8, 4)))
		v177 = base.I32_rem_u_s(v171+v172*int32(3), v176)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 0, 4))) = v177
		v182 = base.I32_rem_u_s(v177+v171+int32(33), v176)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 4, 4))) = v182
		v185 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 16, 8)))
		v189 = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_div(base.F64_convert_i32_u(v177), v185), float64(255)))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18999078, 0, 1))) = uint8(v189)
		v192 = int32(18999104)
		v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 4, 4)))
		v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 0, 4)))
		v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 8, 4)))
		v202 = base.I32_rem_u_s(v196+v197*int32(3), v201)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 0, 4))) = v202
		v207 = base.I32_rem_u_s(v202+v196+int32(33), v201)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 4, 4))) = v207
		v210 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 16, 8)))
		v214 = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_div(base.F64_convert_i32_u(v202), v210), float64(255)))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18999079, 0, 1))) = uint8(v214)
		v216 = int32(18999104)
		v218 = F_getpid(m)
		mBase = m.M
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 16, 8))) = int64(4742290407612743680)
		v222 = int32(1073741823)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 8, 4))) = v222
		v225 = base.I32_rem_u_s(v218+v40, v222)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 4, 4))) = v225
		v228 = base.I32_rem_u_s(l0+v54, v222)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 0, 4))) = v228
		v231 = int32(18999104)
		v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 4, 4)))
		v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 0, 4)))
		v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 8, 4)))
		v241 = base.I32_rem_u_s(v235+v236*int32(3), v240)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 0, 4))) = v241
		v246 = base.I32_rem_u_s(v241+v235+int32(33), v240)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 4, 4))) = v246
		v249 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 18999104, 16, 8)))
		v253 = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_div(base.F64_convert_i32_u(v241), v249), float64(16383)))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18999073, 0, 1))) = uint8(v253)
		v259 = int32(base.Ui32(v253)>>(uint(int32(8))%32)) | int32(128)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18999072, 0, 1))) = uint8(v259)
		v265 = m.G0
		v266 = int32(16)
		v267 = v265 - v266
		m.G0 = v267
		v270 = F___clock_gettime(m, int32(0), v267)
		mBase = m.M
		v271 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 8)))
		v272 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 8, 4))))
		m.G0 = v267 + v266
		v279 = base.I64_div_u_s(v272, int64(1000))
		v286 = m.G0
		v287 = int32(16)
		v288 = v286 - v287
		m.G0 = v288
		v291 = F___clock_gettime(m, int32(1), v288)
		mBase = m.M
		v292 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 8)))
		v293 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 8, 4))))
		m.G0 = v288 + v287
		v301 = base.I64_div_u_s(v293+v292*int64(1000000000), int64(100))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999088, 0, 8))) = (v271*int64(1000000)+v279)*int64(10) - v301 + int64(122192928000000000)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999152, 0, 4))) = int32(0)
		v314 = m.G0
		v316 = v314 - int32(32)
		v318 = v316 + int32(16)
		v319 = int64(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 8))) = v319
		v322 = v316 + int32(24)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 8))) = v319
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 8, 8))) = v319
		v327 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 8, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999128, 0, 8))) = v327
		v331 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999136, 0, 8))) = v331
		v335 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999144, 0, 8))) = v335
	} else {
	}
	return
}
func F_my_vsnprintf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v6 = F_my_vsnprintf_ex(m, int32(18519836), l0, l1, l2, l3)
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F_my_write(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int64
	_ = v40
	var v43 int64
	_ = v43
	var v45 int64
	_ = v45
	var v48 int64
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int64
	_ = v87
	var v88 int64
	_ = v88
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v100 int64
	_ = v100
	var v104 int64
	_ = v104
	var v108 int64
	_ = v108
	var v113 int64
	_ = v113
	var v119 int32
	_ = v119
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v239 int64
	_ = v239
	var v242 int64
	_ = v242
	var v244 int64
	_ = v244
	var v247 int64
	_ = v247
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v286 int64
	_ = v286
	var v287 int64
	_ = v287
	var v289 int32
	_ = v289
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v299 int64
	_ = v299
	var v303 int64
	_ = v303
	var v307 int64
	_ = v307
	var v312 int64
	_ = v312
	var v318 int32
	_ = v318
	var v340 int32
	_ = v340
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v362 int32
	_ = v362
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v398 int64
	_ = v398
	var v401 int64
	_ = v401
	var v403 int64
	_ = v403
	var v406 int64
	_ = v406
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v423 int32
	_ = v423
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	var v435 int32
	_ = v435
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v445 int64
	_ = v445
	var v446 int64
	_ = v446
	var v448 int32
	_ = v448
	var v453 int32
	_ = v453
	var v457 int32
	_ = v457
	var v458 int64
	_ = v458
	var v462 int64
	_ = v462
	var v466 int64
	_ = v466
	var v471 int64
	_ = v471
	var v477 int32
	_ = v477
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v497 int32
	_ = v497
	var v510 int32
	_ = v510
	v5 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	if l2 == v5 {
		v510 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v14 + int32(16)
	return v510
L2:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18892812, 0, 4)))
	if l3&int32(26) != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v23 = int32(0)
	goto L5
L4:
	;
	v23 = v20
	goto L5
L5:
	;
	v24 = v23 | l3
	v31 = m.G0
	v33 = v31 - int32(16)
	m.G0 = v33
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v36 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	if v493&int32(6) != 0 {
		v510 = v5
		goto L1
	} else {
		goto L138
	}
L7:
	;
	if l2 == v69 {
		goto L31
	} else {
		goto L32
	}
L8:
	;
	v38 = F___clock_gettime(m, int32(1), v33)
	mBase = m.M
	v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 8)))
	v43 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4))))
	if v38 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v48 = int64(0)
	goto L10
L10:
	;
	v49 = m.G0
	v51 = v49 - int32(16)
	m.G0 = v51
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 12, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4))) = l1
	v60 = F___wasi_fd_write(m, l0, v51+int32(8), int32(1), v51+int32(4))
	mBase = m.M
	if v60 != 0 {
		goto L15
	} else {
		goto L16
	}
L11:
	;
	v45 = int64(0)
	goto L13
L12:
	;
	v45 = v40*int64(-1000000000) - v43
	goto L13
L13:
	;
	v48 = v45
	goto L10
L14:
	;
	m.G0 = v51 + int32(16)
	v73 = m.G1
	if v69 < int32(0) {
		goto L21
	} else {
		goto L22
	}
L15:
	;
	v61 = m.G1
	if v60 == int32(76) {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	goto L17
L17:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
	v69 = v68
	goto L14
L18:
	;
	v65 = int32(8)
	goto L20
L19:
	;
	v65 = v60
	goto L20
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = v65
	v69 = int32(-1)
	goto L14
L21:
	;
	m.G0 = v33 + int32(16)
	goto L7
L22:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v77 == int32(0) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+int32(344))), 0, 4)))
	if v82 != 0 {
		goto L21
	} else {
		goto L24
	}
L24:
	;
	v83 = m.G1
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	v86 = F___clock_gettime(m, int32(1), v33)
	mBase = m.M
	v87 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4))))
	v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 8)))
	v90 = F___pthread_mutex_lock(m, int32(18771932))
	mBase = m.M
	if base.Ui32(int32(4095)) < base.Ui32(l0) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v119 = F___pthread_mutex_unlock(m, int32(18771932))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = v84
	goto L21
L26:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0<<(uint(int32(2))%32))), 18871616, 4)))
	if v95 < int32(0) {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v99 = v95 * int32(440)
	v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 18829768, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 18829768, 8))) = v100 + base.I64_extend_i32_u(v69)
	v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 18829784, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 18829784, 8))) = v104 + int64(1)
	v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 18829792, 8)))
	if v86 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v113 = int64(0)
	goto L30
L29:
	;
	v113 = v88*int64(1000000000) + v87
	goto L30
L30:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 18829792, 8))) = v108 + (v113 + v48)
	goto L25
L31:
	;
	v491 = l2
	v493 = v24
	v497 = v5
	goto L6
L32:
	;
	goto L33
L33:
	;
	v131 = m.G1
	v133 = l1
	v134 = l2
	v135 = v69
	v136 = v24
	v137 = v5
	v140 = v5
	goto L34
L34:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
	v144 = m.G1
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+int32(368))), 0, 4)))
	goto L36
L35:
	;
	v491 = v162
	v493 = v156
	v497 = v161
	goto L6
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = v143
	v151 = m.G1
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151+int32(368))), 0, 4)))
	goto L37
L37:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 136, 4)))
	if v155 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v156 = v136 & int32(-33)
	goto L40
L39:
	;
	v156 = v136
	goto L40
L40:
	;
	if v135 != int32(-1) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v160 = v135
	goto L43
L42:
	;
	v160 = int32(0)
	goto L43
L43:
	;
	v161 = v160 + v140
	v162 = v134 - v160
	v163 = v133 + v160
	v164 = m.G1
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164+int32(368))), 0, 4)))
	goto L47
L44:
	;
	v389 = m.G0
	v391 = v389 - int32(16)
	m.G0 = v391
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v394 != 0 {
		goto L114
	} else {
		goto L115
	}
L45:
	;
	v213 = int32(1)
	if base.Ui32(v135+v213) <= base.Ui32(v213) {
		goto L66
	} else {
		goto L67
	}
L46:
	;
	v187 = int32(8749509)
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126864, 0, 4)))
	if base.Ui32(v189) <= base.Ui32(l0) {
		v204 = v187
		goto L56
	} else {
		goto L57
	}
L47:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4)))
	if v168 != int32(51) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v171 = m.G1
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171+int32(368))), 0, 4)))
	goto L51
L49:
	;
	goto L50
L50:
	;
	if v156&int32(32) == int32(0) {
		goto L45
	} else {
		goto L54
	}
L51:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
	if v175 != int32(19) {
		goto L45
	} else {
		goto L52
	}
L52:
	;
	if v156&int32(32) != 0 {
		goto L46
	} else {
		goto L53
	}
L53:
	;
	goto L45
L54:
	;
	goto L46
L55:
	;
	F_wait_for_free_space(m, v204, v137)
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L63
	} else {
		goto L64
	}
L56:
	;
	goto L55
L57:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126868, 0, 4)))
	v195 = v192 + l0<<(uint(int32(3))%32)
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
	if v196 == int32(0) {
		v204 = v187
		goto L56
	} else {
		goto L58
	}
L58:
	;
	if int32(0) <= l0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 4, 4)))
	if v201 != 0 {
		v204 = v196
		goto L56
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	v204 = int32(8792933)
	goto L56
L62:
	;
	goto L61
L63:
	;
	return int32(0)
L64:
	;
	v382 = v137 + int32(1)
	goto L44
L65:
	;
	if v135|v137 == int32(0) {
		goto L96
	} else {
		goto L97
	}
L66:
	;
	v217 = m.G1
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217+int32(368))), 0, 4)))
	goto L69
L67:
	;
	goto L68
L68:
	;
	v230 = m.G0
	v232 = v230 - int32(16)
	m.G0 = v232
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v235 != 0 {
		goto L72
	} else {
		goto L73
	}
L69:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4)))
	if v221 != int32(27) {
		goto L65
	} else {
		goto L70
	}
L70:
	;
	goto L68
L71:
	;
	if v268 != v162 {
		v133 = v163
		v134 = v162
		v135 = v268
		v136 = v156
		v140 = v161
		goto L34
	} else {
		goto L95
	}
L72:
	;
	v237 = F___clock_gettime(m, int32(1), v232)
	mBase = m.M
	v239 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 8)))
	v242 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 8, 4))))
	if v237 != 0 {
		goto L75
	} else {
		goto L76
	}
L73:
	;
	v247 = int64(0)
	goto L74
L74:
	;
	v248 = m.G0
	v250 = v248 - int32(16)
	m.G0 = v250
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 12, 4))) = v162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 8, 4))) = v163
	v259 = F___wasi_fd_write(m, l0, v250+int32(8), int32(1), v250+int32(4))
	mBase = m.M
	if v259 != 0 {
		goto L79
	} else {
		goto L80
	}
L75:
	;
	v244 = int64(0)
	goto L77
L76:
	;
	v244 = v239*int64(-1000000000) - v242
	goto L77
L77:
	;
	v247 = v244
	goto L74
L78:
	;
	m.G0 = v250 + int32(16)
	v272 = m.G1
	if v268 < int32(0) {
		goto L85
	} else {
		goto L86
	}
L79:
	;
	v260 = m.G1
	if v259 == int32(76) {
		goto L82
	} else {
		goto L83
	}
L80:
	;
	goto L81
L81:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 4, 4)))
	v268 = v267
	goto L78
L82:
	;
	v264 = int32(8)
	goto L84
L83:
	;
	v264 = v259
	goto L84
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4))) = v264
	v268 = int32(-1)
	goto L78
L85:
	;
	m.G0 = v232 + int32(16)
	goto L71
L86:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v276 == int32(0) {
		goto L85
	} else {
		goto L87
	}
L87:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272+int32(344))), 0, 4)))
	if v281 != 0 {
		goto L85
	} else {
		goto L88
	}
L88:
	;
	v282 = m.G1
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
	v285 = F___clock_gettime(m, int32(1), v232)
	mBase = m.M
	v286 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 8, 4))))
	v287 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 8)))
	v289 = F___pthread_mutex_lock(m, int32(18771932))
	mBase = m.M
	if base.Ui32(int32(4095)) < base.Ui32(l0) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v318 = F___pthread_mutex_unlock(m, int32(18771932))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v283
	goto L85
L90:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0<<(uint(int32(2))%32))), 18871616, 4)))
	if v294 < int32(0) {
		goto L89
	} else {
		goto L91
	}
L91:
	;
	v298 = v294 * int32(440)
	v299 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 18829768, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 18829768, 8))) = v299 + base.I64_extend_i32_u(v268)
	v303 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 18829784, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 18829784, 8))) = v303 + int64(1)
	v307 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 18829792, 8)))
	if v285 != 0 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v312 = int64(0)
	goto L94
L93:
	;
	v312 = v287*int64(1000000000) + v286
	goto L94
L94:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 18829792, 8))) = v307 + (v312 + v247)
	goto L89
L95:
	;
	v491 = v162
	v493 = v156
	v497 = v161
	goto L6
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4))) = int32(22)
	v382 = int32(1)
	goto L44
L97:
	;
	goto L98
L98:
	;
	if v156&int32(6) == int32(0) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v491 = v135
	v493 = v156
	v497 = v161
	goto L6
L100:
	;
	goto L101
L101:
	;
	v340 = int32(-1)
	if v156&int32(26) == int32(0) {
		v510 = v340
		goto L1
	} else {
		goto L102
	}
L102:
	;
	v348 = int32(8749509)
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126864, 0, 4)))
	if base.Ui32(v350) <= base.Ui32(l0) {
		v365 = v348
		goto L104
	} else {
		goto L105
	}
L103:
	;
	v368 = m.G1
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368+int32(368))), 0, 4)))
	goto L111
L104:
	;
	goto L103
L105:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126868, 0, 4)))
	v356 = v353 + l0<<(uint(int32(3))%32)
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4)))
	if v357 == int32(0) {
		v365 = v348
		goto L104
	} else {
		goto L106
	}
L106:
	;
	if int32(0) <= l0 {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 4, 4)))
	if v362 != 0 {
		v365 = v357
		goto L104
	} else {
		goto L110
	}
L108:
	;
	goto L109
L109:
	;
	v365 = int32(8792933)
	goto L104
L110:
	;
	goto L109
L111:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v372
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v365
	F_my_error(m, int32(3), v156&int32(1088)|int32(4), v14)
	mBase = m.M
	v381 = m.ExcPending
	if v381 != 0 {
		goto L63
	} else {
		goto L112
	}
L112:
	;
	v510 = v340
	goto L1
L113:
	;
	if v427 != v162 {
		v133 = v163
		v134 = v162
		v135 = v427
		v136 = v156
		v137 = v382
		v140 = v161
		goto L34
	} else {
		goto L137
	}
L114:
	;
	v396 = F___clock_gettime(m, int32(1), v391)
	mBase = m.M
	v398 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 8)))
	v401 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 8, 4))))
	if v396 != 0 {
		goto L117
	} else {
		goto L118
	}
L115:
	;
	v406 = int64(0)
	goto L116
L116:
	;
	v407 = m.G0
	v409 = v407 - int32(16)
	m.G0 = v409
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 12, 4))) = v162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 8, 4))) = v163
	v418 = F___wasi_fd_write(m, l0, v409+int32(8), int32(1), v409+int32(4))
	mBase = m.M
	if v418 != 0 {
		goto L121
	} else {
		goto L122
	}
L117:
	;
	v403 = int64(0)
	goto L119
L118:
	;
	v403 = v398*int64(-1000000000) - v401
	goto L119
L119:
	;
	v406 = v403
	goto L116
L120:
	;
	m.G0 = v409 + int32(16)
	v431 = m.G1
	if v427 < int32(0) {
		goto L127
	} else {
		goto L128
	}
L121:
	;
	v419 = m.G1
	if v418 == int32(76) {
		goto L124
	} else {
		goto L125
	}
L122:
	;
	goto L123
L123:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 4, 4)))
	v427 = v426
	goto L120
L124:
	;
	v423 = int32(8)
	goto L126
L125:
	;
	v423 = v418
	goto L126
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 4))) = v423
	v427 = int32(-1)
	goto L120
L127:
	;
	m.G0 = v391 + int32(16)
	goto L113
L128:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v435 == int32(0) {
		goto L127
	} else {
		goto L129
	}
L129:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431+int32(344))), 0, 4)))
	if v440 != 0 {
		goto L127
	} else {
		goto L130
	}
L130:
	;
	v441 = m.G1
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 4)))
	v444 = F___clock_gettime(m, int32(1), v391)
	mBase = m.M
	v445 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 8, 4))))
	v446 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 8)))
	v448 = F___pthread_mutex_lock(m, int32(18771932))
	mBase = m.M
	if base.Ui32(int32(4095)) < base.Ui32(l0) {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	v477 = F___pthread_mutex_unlock(m, int32(18771932))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 4))) = v442
	goto L127
L132:
	;
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0<<(uint(int32(2))%32))), 18871616, 4)))
	if v453 < int32(0) {
		goto L131
	} else {
		goto L133
	}
L133:
	;
	v457 = v453 * int32(440)
	v458 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 18829768, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 18829768, 8))) = v458 + base.I64_extend_i32_u(v427)
	v462 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 18829784, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 18829784, 8))) = v462 + int64(1)
	v466 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 18829792, 8)))
	if v444 != 0 {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v471 = int64(0)
	goto L136
L135:
	;
	v471 = v446*int64(1000000000) + v445
	goto L136
L136:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 18829792, 8))) = v466 + (v471 + v406)
	goto L131
L137:
	;
	goto L35
L138:
	;
	v510 = v491 + v497
	goto L1
}
