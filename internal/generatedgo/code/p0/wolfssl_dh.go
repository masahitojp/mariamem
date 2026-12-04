package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_DH_6144_prime(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	if l0 != 0 {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v32 = l0
		v33 = v4
		v34 = int32(0)
		v37 = F_sp_read_radix(m, v33, int32(15925840), int32(16))
		mBase = m.M
		if v34 == int32(0) {
			if v37 == int32(0) {
				v51 = v32
			} else {
				v51 = int32(0)
			}
			return v51
		} else {
			if v37 == int32(0) {
				if v37 == int32(0) {
					v51 = v32
				} else {
					v51 = int32(0)
				}
				return v51
			} else {
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
				F_wolfSSL_Free(m, v34)
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					return int32(0)
				} else {
					v51 = int32(0)
					return v51
				}
			}
		}
	} else {
		v7 = F_wolfSSL_Malloc(m, int32(2068))
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			if v7 == int32(0) {
				v51 = int32(0)
				return v51
			} else {
				v13 = int32(0)
				base.MemoryFill(m, v7, v13, int32(2068))
				v17 = v7 + int32(8)
				if v17 == v13 {
				} else {
					v21 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))) = uint16(v21)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v21
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 1))) = uint8(v21)
					v27 = int32(513)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2, 2))) = uint16(v27)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v17
				v32 = v7
				v33 = v17
				v34 = v7
				v37 = F_sp_read_radix(m, v33, int32(15925840), int32(16))
				mBase = m.M
				if v34 == int32(0) {
					if v37 == int32(0) {
						v51 = v32
					} else {
						v51 = int32(0)
					}
					return v51
				} else {
					if v37 == int32(0) {
						if v37 == int32(0) {
							v51 = v32
						} else {
							v51 = int32(0)
						}
						return v51
					} else {
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
						F_wolfSSL_Free(m, v34)
						mBase = m.M
						v44 = m.ExcPending
						if v44 != 0 {
							return int32(0)
						} else {
							v51 = int32(0)
							return v51
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_DH_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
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
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51, v51__h uint64
	_, _ = v51, v51__h
	var v58 int32
	_ = v58
	if l0 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v6 = l0 + int32(32)
	v7 = int32(1)
	v9 = base.AtomicRmwSub32(m, v6, int32(0), v7)
	if v9 != v7 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(0)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v14 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	if v14 != 0 {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	goto L6
L6:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v29 != 0 {
		goto L16
	} else {
		goto L17
	}
L7:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v23 != 0 {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	F_sp_clear(m, v14)
	mBase = m.M
	F_sp_clear(m, v14+int32(2060))
	mBase = m.M
	F_sp_clear(m, v14+int32(4120))
	mBase = m.M
	goto L10
L9:
	;
	goto L10
L10:
	;
	goto L7
L11:
	;
	F_wolfSSL_Free(m, v23)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
	goto L6
L14:
	;
	return
L15:
	;
	goto L13
L16:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	F_wolfSSL_Free(m, v29)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L14
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v33 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L18
L20:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	F_wolfSSL_Free(m, v33)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L14
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v37 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	goto L22
L24:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
	F_wolfSSL_Free(m, v37)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L14
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v41 != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	goto L26
L28:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	F_wolfSSL_Free(m, v41)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L14
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v45 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	goto L30
L32:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
	F_wolfSSL_Free(m, v45)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L14
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v49 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v49
	v51, v51__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(16), v51, v51__h)
	base.Simd_p_v128_store(m, l0, v49, v51, v51__h)
	F_wolfSSL_Free(m, l0)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L14
	} else {
		goto L36
	}
L35:
	;
	goto L34
L36:
	;
	goto L1
}
func F_wolfSSL_DH_new_by_nid(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	v3 = F_wolfSSL_DH_new(m)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		if v3 == int32(0) {
			return int32(0)
		} else {
			if l0 != int32(1126) {
				v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
				if v77 != 0 {
					v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4)))
					F_wolfSSL_Free(m, v77)
					mBase = m.M
					v80 = m.ExcPending
					if v80 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4))) = int32(0)
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4)))
						if v83 != 0 {
							v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 4, 4)))
							F_wolfSSL_Free(m, v83)
							mBase = m.M
							v86 = m.ExcPending
							if v86 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4))) = int32(0)
								F_wolfSSL_DH_free(m, v3)
								mBase = m.M
								v90 = m.ExcPending
								if v90 != 0 {
									return int32(0)
								} else {
									return int32(0)
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4))) = int32(0)
							F_wolfSSL_DH_free(m, v3)
							mBase = m.M
							v90 = m.ExcPending
							if v90 != 0 {
								return int32(0)
							} else {
								return int32(0)
							}
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4))) = int32(0)
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4)))
					if v83 != 0 {
						v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 4, 4)))
						F_wolfSSL_Free(m, v83)
						mBase = m.M
						v86 = m.ExcPending
						if v86 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4))) = int32(0)
							F_wolfSSL_DH_free(m, v3)
							mBase = m.M
							v90 = m.ExcPending
							if v90 != 0 {
								return int32(0)
							} else {
								return int32(0)
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4))) = int32(0)
						F_wolfSSL_DH_free(m, v3)
						mBase = m.M
						v90 = m.ExcPending
						if v90 != 0 {
							return int32(0)
						} else {
							return int32(0)
						}
					}
				}
			} else {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18537416, 0, 4)))
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18537420, 0, 4)))
				v18 = F_wolfSSL_BN_bin2bn(m, v14, v16, int32(0))
				mBase = m.M
				v19 = m.ExcPending
				if v19 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4))) = v18
					if v18 == int32(0) {
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
						if v77 != 0 {
							v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4)))
							F_wolfSSL_Free(m, v77)
							mBase = m.M
							v80 = m.ExcPending
							if v80 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4))) = int32(0)
								v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4)))
								if v83 != 0 {
									v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 4, 4)))
									F_wolfSSL_Free(m, v83)
									mBase = m.M
									v86 = m.ExcPending
									if v86 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4))) = int32(0)
										F_wolfSSL_DH_free(m, v3)
										mBase = m.M
										v90 = m.ExcPending
										if v90 != 0 {
											return int32(0)
										} else {
											return int32(0)
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4))) = int32(0)
									F_wolfSSL_DH_free(m, v3)
									mBase = m.M
									v90 = m.ExcPending
									if v90 != 0 {
										return int32(0)
									} else {
										return int32(0)
									}
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4))) = int32(0)
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4)))
							if v83 != 0 {
								v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 4, 4)))
								F_wolfSSL_Free(m, v83)
								mBase = m.M
								v86 = m.ExcPending
								if v86 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4))) = int32(0)
									F_wolfSSL_DH_free(m, v3)
									mBase = m.M
									v90 = m.ExcPending
									if v90 != 0 {
										return int32(0)
									} else {
										return int32(0)
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4))) = int32(0)
								F_wolfSSL_DH_free(m, v3)
								mBase = m.M
								v90 = m.ExcPending
								if v90 != 0 {
									return int32(0)
								} else {
									return int32(0)
								}
							}
						}
					} else {
						v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18537424, 0, 4)))
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18537428, 0, 4)))
						v28 = F_wolfSSL_BN_bin2bn(m, v24, v26, int32(0))
						mBase = m.M
						v29 = m.ExcPending
						if v29 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4))) = v28
							if v28 == int32(0) {
								v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
								if v77 != 0 {
									v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4)))
									F_wolfSSL_Free(m, v77)
									mBase = m.M
									v80 = m.ExcPending
									if v80 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4))) = int32(0)
										v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4)))
										if v83 != 0 {
											v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 4, 4)))
											F_wolfSSL_Free(m, v83)
											mBase = m.M
											v86 = m.ExcPending
											if v86 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4))) = int32(0)
												F_wolfSSL_DH_free(m, v3)
												mBase = m.M
												v90 = m.ExcPending
												if v90 != 0 {
													return int32(0)
												} else {
													return int32(0)
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4))) = int32(0)
											F_wolfSSL_DH_free(m, v3)
											mBase = m.M
											v90 = m.ExcPending
											if v90 != 0 {
												return int32(0)
											} else {
												return int32(0)
											}
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4))) = int32(0)
									v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4)))
									if v83 != 0 {
										v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 4, 4)))
										F_wolfSSL_Free(m, v83)
										mBase = m.M
										v86 = m.ExcPending
										if v86 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4))) = int32(0)
											F_wolfSSL_DH_free(m, v3)
											mBase = m.M
											v90 = m.ExcPending
											if v90 != 0 {
												return int32(0)
											} else {
												return int32(0)
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4))) = int32(0)
										F_wolfSSL_DH_free(m, v3)
										mBase = m.M
										v90 = m.ExcPending
										if v90 != 0 {
											return int32(0)
										} else {
											return int32(0)
										}
									}
								}
							} else {
								if v3 == int32(0) {
									v73 = int32(-1)
								} else {
									v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
									if v38 == int32(0) {
										v73 = int32(-1)
									} else {
										v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4)))
										if v41 != 0 {
											v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 20, 4)))
											v44 = F_wc_FreeDhKey(m, v43)
											mBase = m.M
											v45 = int32(-1)
											v46 = F_wc_InitDhKey(m, v43)
											mBase = m.M
											if v46 != 0 {
												v69 = v45
											} else {
												v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
												if v47 == int32(0) {
													v69 = v45
												} else {
													if v43 == int32(0) {
														v69 = v45
													} else {
														v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
														if v52 == int32(0) {
															v69 = v45
														} else {
															v55 = F_sp_copy(m, v52, v43)
															mBase = m.M
															if v55 != 0 {
																v69 = v45
															} else {
																v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4)))
																if v56 == int32(0) {
																	v69 = v45
																} else {
																	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4)))
																	if v59 == int32(0) {
																		v69 = v45
																	} else {
																		v64 = F_sp_copy(m, v59, v43+int32(2060))
																		mBase = m.M
																		if v64 != 0 {
																			v69 = v45
																		} else {
																			v65 = int32(1)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 24, 1))) = uint8(v65)
																			v69 = v65
																		}
																	}
																}
															}
														}
													}
												}
											}
											v73 = v69
										} else {
											v73 = int32(-1)
										}
									}
								}
								if v73 == int32(1) {
									v93 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 25, 1))) = uint8(v93)
									return v3
								} else {
									v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
									if v77 != 0 {
										v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4)))
										F_wolfSSL_Free(m, v77)
										mBase = m.M
										v80 = m.ExcPending
										if v80 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4))) = int32(0)
											v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4)))
											if v83 != 0 {
												v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 4, 4)))
												F_wolfSSL_Free(m, v83)
												mBase = m.M
												v86 = m.ExcPending
												if v86 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4))) = int32(0)
													F_wolfSSL_DH_free(m, v3)
													mBase = m.M
													v90 = m.ExcPending
													if v90 != 0 {
														return int32(0)
													} else {
														return int32(0)
													}
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4))) = int32(0)
												F_wolfSSL_DH_free(m, v3)
												mBase = m.M
												v90 = m.ExcPending
												if v90 != 0 {
													return int32(0)
												} else {
													return int32(0)
												}
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4))) = int32(0)
										v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4)))
										if v83 != 0 {
											v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 4, 4)))
											F_wolfSSL_Free(m, v83)
											mBase = m.M
											v86 = m.ExcPending
											if v86 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4))) = int32(0)
												F_wolfSSL_DH_free(m, v3)
												mBase = m.M
												v90 = m.ExcPending
												if v90 != 0 {
													return int32(0)
												} else {
													return int32(0)
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4))) = int32(0)
											F_wolfSSL_DH_free(m, v3)
											mBase = m.M
											v90 = m.ExcPending
											if v90 != 0 {
												return int32(0)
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
func F_wolfSSL_DH_set0_key(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	if l0 == int32(0) {
		if l0 == int32(0) {
			return base.B2i32(l0 != int32(0))
		} else {
			if l2 == int32(0) {
				return base.B2i32(l0 != int32(0))
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				if v21 != 0 {
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
					if v22 == int32(0) {
					} else {
						if v22 != 0 {
							v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2, 2))))
							v30 = v28 << (uint(int32(2)) % 32)
							v31 = base.AtomicFence(m)
							v33 = v22 + int32(8)
							if v33&int32(3) == int32(0) {
								v76 = v30
								v77 = v33
								if base.Ui32(int32(4)) <= base.Ui32(v76) {
									v81 = v76 & int32(-4)
									if v81 != 0 {
										base.MemoryFill(m, v77, int32(0), v81)
									} else {
									}
									v87 = v76 & int32(3)
									v88 = v77 + v81
								} else {
									v87 = v76
									v88 = v77
								}
								if v87 == int32(0) {
								} else {
									if v87 == int32(0) {
									} else {
										base.MemoryFill(m, v88, int32(0), v87)
									}
								}
								v96 = base.AtomicFence(m)
							} else {
								if v28 == int32(0) {
								} else {
									v40 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 1))) = uint8(v40)
									v43 = v22 + int32(9)
									if v43&int32(3) == v40 {
										v76 = v30 - int32(1)
										v77 = v43
									} else {
										v50 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 9, 1))) = uint8(v50)
										v53 = v22 + int32(10)
										if v53&int32(3) == v50 {
											v76 = v30 - int32(2)
											v77 = v53
										} else {
											v60 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 10, 1))) = uint8(v60)
											v63 = v22 + int32(11)
											if v63&int32(3) == v60 {
												v76 = v30 - int32(3)
												v77 = v63
											} else {
												v70 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 11, 1))) = uint8(v70)
												v76 = v30 - int32(4)
												v77 = v22 + int32(12)
											}
										}
									}
									if base.Ui32(int32(4)) <= base.Ui32(v76) {
										v81 = v76 & int32(-4)
										if v81 != 0 {
											base.MemoryFill(m, v77, int32(0), v81)
										} else {
										}
										v87 = v76 & int32(3)
										v88 = v77 + v81
									} else {
										v87 = v76
										v88 = v77
									}
									if v87 == int32(0) {
									} else {
										if v87 == int32(0) {
										} else {
											base.MemoryFill(m, v88, int32(0), v87)
										}
									}
									v96 = base.AtomicFence(m)
								}
							}
							v100 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 2))) = uint16(v100)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v100
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 1))) = uint8(v100)
						} else {
						}
						v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
					}
					F_wolfSSL_Free(m, v21)
					mBase = m.M
					v113 = m.ExcPending
					if v113 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l2
						return base.B2i32(l0 != int32(0))
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l2
					return base.B2i32(l0 != int32(0))
				}
			}
		}
	} else {
		if l1 == int32(0) {
			if l0 == int32(0) {
				return base.B2i32(l0 != int32(0))
			} else {
				if l2 == int32(0) {
					return base.B2i32(l0 != int32(0))
				} else {
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					if v21 != 0 {
						v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
						if v22 == int32(0) {
						} else {
							if v22 != 0 {
								v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2, 2))))
								v30 = v28 << (uint(int32(2)) % 32)
								v31 = base.AtomicFence(m)
								v33 = v22 + int32(8)
								if v33&int32(3) == int32(0) {
									v76 = v30
									v77 = v33
									if base.Ui32(int32(4)) <= base.Ui32(v76) {
										v81 = v76 & int32(-4)
										if v81 != 0 {
											base.MemoryFill(m, v77, int32(0), v81)
										} else {
										}
										v87 = v76 & int32(3)
										v88 = v77 + v81
									} else {
										v87 = v76
										v88 = v77
									}
									if v87 == int32(0) {
									} else {
										if v87 == int32(0) {
										} else {
											base.MemoryFill(m, v88, int32(0), v87)
										}
									}
									v96 = base.AtomicFence(m)
								} else {
									if v28 == int32(0) {
									} else {
										v40 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 1))) = uint8(v40)
										v43 = v22 + int32(9)
										if v43&int32(3) == v40 {
											v76 = v30 - int32(1)
											v77 = v43
										} else {
											v50 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 9, 1))) = uint8(v50)
											v53 = v22 + int32(10)
											if v53&int32(3) == v50 {
												v76 = v30 - int32(2)
												v77 = v53
											} else {
												v60 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 10, 1))) = uint8(v60)
												v63 = v22 + int32(11)
												if v63&int32(3) == v60 {
													v76 = v30 - int32(3)
													v77 = v63
												} else {
													v70 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 11, 1))) = uint8(v70)
													v76 = v30 - int32(4)
													v77 = v22 + int32(12)
												}
											}
										}
										if base.Ui32(int32(4)) <= base.Ui32(v76) {
											v81 = v76 & int32(-4)
											if v81 != 0 {
												base.MemoryFill(m, v77, int32(0), v81)
											} else {
											}
											v87 = v76 & int32(3)
											v88 = v77 + v81
										} else {
											v87 = v76
											v88 = v77
										}
										if v87 == int32(0) {
										} else {
											if v87 == int32(0) {
											} else {
												base.MemoryFill(m, v88, int32(0), v87)
											}
										}
										v96 = base.AtomicFence(m)
									}
								}
								v100 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 2))) = uint16(v100)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v100
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 1))) = uint8(v100)
							} else {
							}
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
						}
						F_wolfSSL_Free(m, v21)
						mBase = m.M
						v113 = m.ExcPending
						if v113 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l2
							return base.B2i32(l0 != int32(0))
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l2
						return base.B2i32(l0 != int32(0))
					}
				}
			}
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			if v9 != 0 {
				v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
				F_wolfSSL_Free(m, v9)
				mBase = m.M
				v14 = m.ExcPending
				if v14 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = l1
					if l0 == int32(0) {
						return base.B2i32(l0 != int32(0))
					} else {
						if l2 == int32(0) {
							return base.B2i32(l0 != int32(0))
						} else {
							v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							if v21 != 0 {
								v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
								if v22 == int32(0) {
								} else {
									if v22 != 0 {
										v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2, 2))))
										v30 = v28 << (uint(int32(2)) % 32)
										v31 = base.AtomicFence(m)
										v33 = v22 + int32(8)
										if v33&int32(3) == int32(0) {
											v76 = v30
											v77 = v33
											if base.Ui32(int32(4)) <= base.Ui32(v76) {
												v81 = v76 & int32(-4)
												if v81 != 0 {
													base.MemoryFill(m, v77, int32(0), v81)
												} else {
												}
												v87 = v76 & int32(3)
												v88 = v77 + v81
											} else {
												v87 = v76
												v88 = v77
											}
											if v87 == int32(0) {
											} else {
												if v87 == int32(0) {
												} else {
													base.MemoryFill(m, v88, int32(0), v87)
												}
											}
											v96 = base.AtomicFence(m)
										} else {
											if v28 == int32(0) {
											} else {
												v40 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 1))) = uint8(v40)
												v43 = v22 + int32(9)
												if v43&int32(3) == v40 {
													v76 = v30 - int32(1)
													v77 = v43
												} else {
													v50 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 9, 1))) = uint8(v50)
													v53 = v22 + int32(10)
													if v53&int32(3) == v50 {
														v76 = v30 - int32(2)
														v77 = v53
													} else {
														v60 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 10, 1))) = uint8(v60)
														v63 = v22 + int32(11)
														if v63&int32(3) == v60 {
															v76 = v30 - int32(3)
															v77 = v63
														} else {
															v70 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 11, 1))) = uint8(v70)
															v76 = v30 - int32(4)
															v77 = v22 + int32(12)
														}
													}
												}
												if base.Ui32(int32(4)) <= base.Ui32(v76) {
													v81 = v76 & int32(-4)
													if v81 != 0 {
														base.MemoryFill(m, v77, int32(0), v81)
													} else {
													}
													v87 = v76 & int32(3)
													v88 = v77 + v81
												} else {
													v87 = v76
													v88 = v77
												}
												if v87 == int32(0) {
												} else {
													if v87 == int32(0) {
													} else {
														base.MemoryFill(m, v88, int32(0), v87)
													}
												}
												v96 = base.AtomicFence(m)
											}
										}
										v100 = int32(0)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 2))) = uint16(v100)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v100
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 1))) = uint8(v100)
									} else {
									}
									v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
								}
								F_wolfSSL_Free(m, v21)
								mBase = m.M
								v113 = m.ExcPending
								if v113 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l2
									return base.B2i32(l0 != int32(0))
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l2
								return base.B2i32(l0 != int32(0))
							}
						}
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = l1
				if l0 == int32(0) {
					return base.B2i32(l0 != int32(0))
				} else {
					if l2 == int32(0) {
						return base.B2i32(l0 != int32(0))
					} else {
						v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						if v21 != 0 {
							v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
							if v22 == int32(0) {
							} else {
								if v22 != 0 {
									v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2, 2))))
									v30 = v28 << (uint(int32(2)) % 32)
									v31 = base.AtomicFence(m)
									v33 = v22 + int32(8)
									if v33&int32(3) == int32(0) {
										v76 = v30
										v77 = v33
										if base.Ui32(int32(4)) <= base.Ui32(v76) {
											v81 = v76 & int32(-4)
											if v81 != 0 {
												base.MemoryFill(m, v77, int32(0), v81)
											} else {
											}
											v87 = v76 & int32(3)
											v88 = v77 + v81
										} else {
											v87 = v76
											v88 = v77
										}
										if v87 == int32(0) {
										} else {
											if v87 == int32(0) {
											} else {
												base.MemoryFill(m, v88, int32(0), v87)
											}
										}
										v96 = base.AtomicFence(m)
									} else {
										if v28 == int32(0) {
										} else {
											v40 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 1))) = uint8(v40)
											v43 = v22 + int32(9)
											if v43&int32(3) == v40 {
												v76 = v30 - int32(1)
												v77 = v43
											} else {
												v50 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 9, 1))) = uint8(v50)
												v53 = v22 + int32(10)
												if v53&int32(3) == v50 {
													v76 = v30 - int32(2)
													v77 = v53
												} else {
													v60 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 10, 1))) = uint8(v60)
													v63 = v22 + int32(11)
													if v63&int32(3) == v60 {
														v76 = v30 - int32(3)
														v77 = v63
													} else {
														v70 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 11, 1))) = uint8(v70)
														v76 = v30 - int32(4)
														v77 = v22 + int32(12)
													}
												}
											}
											if base.Ui32(int32(4)) <= base.Ui32(v76) {
												v81 = v76 & int32(-4)
												if v81 != 0 {
													base.MemoryFill(m, v77, int32(0), v81)
												} else {
												}
												v87 = v76 & int32(3)
												v88 = v77 + v81
											} else {
												v87 = v76
												v88 = v77
											}
											if v87 == int32(0) {
											} else {
												if v87 == int32(0) {
												} else {
													base.MemoryFill(m, v88, int32(0), v87)
												}
											}
											v96 = base.AtomicFence(m)
										}
									}
									v100 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 2))) = uint16(v100)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v100
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 1))) = uint8(v100)
								} else {
								}
								v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
							}
							F_wolfSSL_Free(m, v21)
							mBase = m.M
							v113 = m.ExcPending
							if v113 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l2
								return base.B2i32(l0 != int32(0))
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l2
							return base.B2i32(l0 != int32(0))
						}
					}
				}
			}
		}
	}
}
