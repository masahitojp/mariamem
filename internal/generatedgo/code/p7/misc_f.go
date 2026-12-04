package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_FreeDecodedCRL(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	if v5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v7 = v5
	goto L4
L2:
	;
	goto L3
L3:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	if v20 != 0 {
		goto L13
	} else {
		goto L14
	}
L4:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 36, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 80, 4)))
	if v11 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	F_wolfSSL_Free(m, v11)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	F_wolfSSL_Free(m, v7)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L9
	} else {
		goto L11
	}
L9:
	;
	return
L10:
	;
	goto L8
L11:
	;
	if v10 != 0 {
		v7 = v10
		goto L4
	} else {
		goto L12
	}
L12:
	;
	goto L5
L13:
	;
	F_wolfSSL_Free(m, v20)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L9
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	return
L16:
	;
	goto L15
}
func F_FreeSignatureCtx(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	if l0 != 0 {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v4 != 0 {
			F_wolfSSL_Free(m, v4)
			mBase = m.M
			v6 = m.ExcPending
			if v6 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
				v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				if v9 != 0 {
					F_wolfSSL_Free(m, v9)
					mBase = m.M
					v11 = m.ExcPending
					if v11 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
						v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						if v14 != 0 {
							v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
							switch v15 - int32(2025223203) {
							case 0, 5:
								v54 = F_wc_FreeRsaKey(m, v14)
								mBase = m.M
								v55 = m.ExcPending
								if v55 != 0 {
									return
								} else {
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									if v69 == int32(0) {
										v75 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v75
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v75
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
										return
									} else {
										F_wolfSSL_Free(m, v69)
										mBase = m.M
										v73 = m.ExcPending
										if v73 != 0 {
											return
										} else {
											v75 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v75
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v75
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
											return
										}
									}
								}
							case 1, 2, 3, 4:
								v75 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v75
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v75
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
								return
							default:
								if v15 == int32(826901527) {
									if v14 != 0 {
										F_sp_clear(m, v14+int32(24))
										mBase = m.M
										F_sp_clear(m, v14+int32(2084))
										mBase = m.M
										F_sp_clear(m, v14+int32(4144))
										mBase = m.M
										F_sp_forcezero(m, v14+int32(6208))
										mBase = m.M
									} else {
									}
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									if v69 == int32(0) {
										v75 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v75
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v75
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
										return
									} else {
										F_wolfSSL_Free(m, v69)
										mBase = m.M
										v73 = m.ExcPending
										if v73 != 0 {
											return
										} else {
											v75 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v75
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v75
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
											return
										}
									}
								} else {
									if v15 != int32(2140104148) {
										v75 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v75
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v75
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
										return
									} else {
										if v14 != 0 {
											v24 = base.AtomicFence(m)
											v26 = v14 & int32(3)
											if v26 == int32(0) {
												base.MemoryFill(m, v14, int32(0), int32(104))
											} else {
												v33 = int32(4) - v26
												if v33 != 0 {
													base.MemoryFill(m, v14, int32(0), v33)
												} else {
												}
												v36 = v14 + v33
												v37 = int32(0)
												base.MemoryFill(m, v36, v37, int32(100))
												if v26 == v37 {
												} else {
													if v26 == int32(0) {
													} else {
														base.MemoryFill(m, v36+int32(100), int32(0), v26)
													}
												}
											}
											v50 = base.AtomicFence(m)
										} else {
										}
										v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
										if v69 == int32(0) {
											v75 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v75
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v75
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
											return
										} else {
											F_wolfSSL_Free(m, v69)
											mBase = m.M
											v73 = m.ExcPending
											if v73 != 0 {
												return
											} else {
												v75 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v75
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v75
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
												return
											}
										}
									}
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
							return
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
					v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					if v14 != 0 {
						v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
						switch v15 - int32(2025223203) {
						case 0, 5:
							v54 = F_wc_FreeRsaKey(m, v14)
							mBase = m.M
							v55 = m.ExcPending
							if v55 != 0 {
								return
							} else {
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								if v69 == int32(0) {
									v75 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v75
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v75
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
									return
								} else {
									F_wolfSSL_Free(m, v69)
									mBase = m.M
									v73 = m.ExcPending
									if v73 != 0 {
										return
									} else {
										v75 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v75
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v75
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
										return
									}
								}
							}
						case 1, 2, 3, 4:
							v75 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v75
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v75
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
							return
						default:
							if v15 == int32(826901527) {
								if v14 != 0 {
									F_sp_clear(m, v14+int32(24))
									mBase = m.M
									F_sp_clear(m, v14+int32(2084))
									mBase = m.M
									F_sp_clear(m, v14+int32(4144))
									mBase = m.M
									F_sp_forcezero(m, v14+int32(6208))
									mBase = m.M
								} else {
								}
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								if v69 == int32(0) {
									v75 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v75
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v75
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
									return
								} else {
									F_wolfSSL_Free(m, v69)
									mBase = m.M
									v73 = m.ExcPending
									if v73 != 0 {
										return
									} else {
										v75 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v75
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v75
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
										return
									}
								}
							} else {
								if v15 != int32(2140104148) {
									v75 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v75
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v75
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
									return
								} else {
									if v14 != 0 {
										v24 = base.AtomicFence(m)
										v26 = v14 & int32(3)
										if v26 == int32(0) {
											base.MemoryFill(m, v14, int32(0), int32(104))
										} else {
											v33 = int32(4) - v26
											if v33 != 0 {
												base.MemoryFill(m, v14, int32(0), v33)
											} else {
											}
											v36 = v14 + v33
											v37 = int32(0)
											base.MemoryFill(m, v36, v37, int32(100))
											if v26 == v37 {
											} else {
												if v26 == int32(0) {
												} else {
													base.MemoryFill(m, v36+int32(100), int32(0), v26)
												}
											}
										}
										v50 = base.AtomicFence(m)
									} else {
									}
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									if v69 == int32(0) {
										v75 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v75
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v75
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
										return
									} else {
										F_wolfSSL_Free(m, v69)
										mBase = m.M
										v73 = m.ExcPending
										if v73 != 0 {
											return
										} else {
											v75 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v75
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v75
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
											return
										}
									}
								}
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
						return
					}
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			if v9 != 0 {
				F_wolfSSL_Free(m, v9)
				mBase = m.M
				v11 = m.ExcPending
				if v11 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
					v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					if v14 != 0 {
						v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
						switch v15 - int32(2025223203) {
						case 0, 5:
							v54 = F_wc_FreeRsaKey(m, v14)
							mBase = m.M
							v55 = m.ExcPending
							if v55 != 0 {
								return
							} else {
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								if v69 == int32(0) {
									v75 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v75
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v75
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
									return
								} else {
									F_wolfSSL_Free(m, v69)
									mBase = m.M
									v73 = m.ExcPending
									if v73 != 0 {
										return
									} else {
										v75 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v75
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v75
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
										return
									}
								}
							}
						case 1, 2, 3, 4:
							v75 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v75
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v75
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
							return
						default:
							if v15 == int32(826901527) {
								if v14 != 0 {
									F_sp_clear(m, v14+int32(24))
									mBase = m.M
									F_sp_clear(m, v14+int32(2084))
									mBase = m.M
									F_sp_clear(m, v14+int32(4144))
									mBase = m.M
									F_sp_forcezero(m, v14+int32(6208))
									mBase = m.M
								} else {
								}
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								if v69 == int32(0) {
									v75 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v75
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v75
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
									return
								} else {
									F_wolfSSL_Free(m, v69)
									mBase = m.M
									v73 = m.ExcPending
									if v73 != 0 {
										return
									} else {
										v75 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v75
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v75
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
										return
									}
								}
							} else {
								if v15 != int32(2140104148) {
									v75 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v75
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v75
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
									return
								} else {
									if v14 != 0 {
										v24 = base.AtomicFence(m)
										v26 = v14 & int32(3)
										if v26 == int32(0) {
											base.MemoryFill(m, v14, int32(0), int32(104))
										} else {
											v33 = int32(4) - v26
											if v33 != 0 {
												base.MemoryFill(m, v14, int32(0), v33)
											} else {
											}
											v36 = v14 + v33
											v37 = int32(0)
											base.MemoryFill(m, v36, v37, int32(100))
											if v26 == v37 {
											} else {
												if v26 == int32(0) {
												} else {
													base.MemoryFill(m, v36+int32(100), int32(0), v26)
												}
											}
										}
										v50 = base.AtomicFence(m)
									} else {
									}
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									if v69 == int32(0) {
										v75 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v75
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v75
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
										return
									} else {
										F_wolfSSL_Free(m, v69)
										mBase = m.M
										v73 = m.ExcPending
										if v73 != 0 {
											return
										} else {
											v75 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v75
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v75
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
											return
										}
									}
								}
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
						return
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				if v14 != 0 {
					v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
					switch v15 - int32(2025223203) {
					case 0, 5:
						v54 = F_wc_FreeRsaKey(m, v14)
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
							return
						} else {
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							if v69 == int32(0) {
								v75 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v75
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v75
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
								return
							} else {
								F_wolfSSL_Free(m, v69)
								mBase = m.M
								v73 = m.ExcPending
								if v73 != 0 {
									return
								} else {
									v75 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v75
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v75
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
									return
								}
							}
						}
					case 1, 2, 3, 4:
						v75 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v75
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v75
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
						return
					default:
						if v15 == int32(826901527) {
							if v14 != 0 {
								F_sp_clear(m, v14+int32(24))
								mBase = m.M
								F_sp_clear(m, v14+int32(2084))
								mBase = m.M
								F_sp_clear(m, v14+int32(4144))
								mBase = m.M
								F_sp_forcezero(m, v14+int32(6208))
								mBase = m.M
							} else {
							}
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							if v69 == int32(0) {
								v75 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v75
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v75
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
								return
							} else {
								F_wolfSSL_Free(m, v69)
								mBase = m.M
								v73 = m.ExcPending
								if v73 != 0 {
									return
								} else {
									v75 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v75
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v75
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
									return
								}
							}
						} else {
							if v15 != int32(2140104148) {
								v75 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v75
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v75
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
								return
							} else {
								if v14 != 0 {
									v24 = base.AtomicFence(m)
									v26 = v14 & int32(3)
									if v26 == int32(0) {
										base.MemoryFill(m, v14, int32(0), int32(104))
									} else {
										v33 = int32(4) - v26
										if v33 != 0 {
											base.MemoryFill(m, v14, int32(0), v33)
										} else {
										}
										v36 = v14 + v33
										v37 = int32(0)
										base.MemoryFill(m, v36, v37, int32(100))
										if v26 == v37 {
										} else {
											if v26 == int32(0) {
											} else {
												base.MemoryFill(m, v36+int32(100), int32(0), v26)
											}
										}
									}
									v50 = base.AtomicFence(m)
								} else {
								}
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								if v69 == int32(0) {
									v75 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v75
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v75
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
									return
								} else {
									F_wolfSSL_Free(m, v69)
									mBase = m.M
									v73 = m.ExcPending
									if v73 != 0 {
										return
									} else {
										v75 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v75
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v75
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
										return
									}
								}
							}
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
					return
				}
			}
		}
	} else {
		return
	}
}
func F_Free_HS_Hashes(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v196 int32
	_ = v196
	if l0 != 0 {
		v7 = l0 + int32(556)
		if v7 != 0 {
			v10 = base.AtomicFence(m)
			v12 = v7 & int32(3)
			if v12 == int32(0) {
				base.MemoryFill(m, v7, int32(0), int32(112))
			} else {
				v19 = int32(4) - v12
				if v19 != 0 {
					base.MemoryFill(m, v7, int32(0), v19)
				} else {
				}
				v22 = v7 + v19
				v23 = int32(0)
				base.MemoryFill(m, v22, v23, int32(108))
				if v12 == v23 {
				} else {
					if v12 == int32(0) {
					} else {
						base.MemoryFill(m, v22+int32(108), int32(0), v12)
					}
				}
			}
			v36 = base.AtomicFence(m)
		} else {
		}
		v41 = l0 + int32(672)
		if v41 != 0 {
			v44 = base.AtomicFence(m)
			v46 = v41 & int32(3)
			if v46 == int32(0) {
				base.MemoryFill(m, v41, int32(0), int32(224))
			} else {
				v53 = int32(4) - v46
				if v53 != 0 {
					base.MemoryFill(m, v41, int32(0), v53)
				} else {
				}
				v56 = v41 + v53
				v57 = int32(0)
				base.MemoryFill(m, v56, v57, int32(220))
				if v46 == v57 {
				} else {
					if v46 == int32(0) {
					} else {
						base.MemoryFill(m, v56+int32(220), int32(0), v46)
					}
				}
			}
			v70 = base.AtomicFence(m)
		} else {
		}
		v75 = l0 + int32(896)
		if v75 != 0 {
			v78 = base.AtomicFence(m)
			v80 = v75 & int32(3)
			if v80 == int32(0) {
				base.MemoryFill(m, v75, int32(0), int32(224))
			} else {
				v87 = int32(4) - v80
				if v87 != 0 {
					base.MemoryFill(m, v75, int32(0), v87)
				} else {
				}
				v90 = v75 + v87
				v91 = int32(0)
				base.MemoryFill(m, v90, v91, int32(220))
				if v80 == v91 {
				} else {
					if v80 == int32(0) {
					} else {
						base.MemoryFill(m, v90+int32(220), int32(0), v80)
					}
				}
			}
			v104 = base.AtomicFence(m)
		} else {
		}
		v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1120, 4)))
		if v108 != 0 {
			v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1124, 4)))
			v110 = base.AtomicFence(m)
			if v108&int32(3) == int32(0) {
				v160 = v108
				v161 = v109
				if base.Ui32(int32(4)) <= base.Ui32(v161) {
					v166 = v161 & int32(-4)
					if v166 != 0 {
						base.MemoryFill(m, v160, int32(0), v166)
					} else {
					}
					v172 = v160 + v166
					v173 = v161 & int32(3)
				} else {
					v172 = v160
					v173 = v161
				}
				if v173 == int32(0) {
				} else {
					if v173 == int32(0) {
					} else {
						base.MemoryFill(m, v172, int32(0), v173)
					}
				}
				v181 = base.AtomicFence(m)
			} else {
				if v109 == int32(0) {
				} else {
					v117 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))) = uint8(v117)
					v119 = int32(1)
					v120 = v109 - v119
					v122 = v108 + v119
					if v122&int32(3) == v117 {
						v160 = v122
						v161 = v120
						if base.Ui32(int32(4)) <= base.Ui32(v161) {
							v166 = v161 & int32(-4)
							if v166 != 0 {
								base.MemoryFill(m, v160, int32(0), v166)
							} else {
							}
							v172 = v160 + v166
							v173 = v161 & int32(3)
						} else {
							v172 = v160
							v173 = v161
						}
						if v173 == int32(0) {
						} else {
							if v173 == int32(0) {
							} else {
								base.MemoryFill(m, v172, int32(0), v173)
							}
						}
						v181 = base.AtomicFence(m)
					} else {
						if v120 == int32(0) {
						} else {
							v129 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 1, 1))) = uint8(v129)
							v131 = int32(2)
							v132 = v109 - v131
							v134 = v108 + v131
							if v134&int32(3) == v129 {
								v160 = v134
								v161 = v132
								if base.Ui32(int32(4)) <= base.Ui32(v161) {
									v166 = v161 & int32(-4)
									if v166 != 0 {
										base.MemoryFill(m, v160, int32(0), v166)
									} else {
									}
									v172 = v160 + v166
									v173 = v161 & int32(3)
								} else {
									v172 = v160
									v173 = v161
								}
								if v173 == int32(0) {
								} else {
									if v173 == int32(0) {
									} else {
										base.MemoryFill(m, v172, int32(0), v173)
									}
								}
								v181 = base.AtomicFence(m)
							} else {
								if v132 == int32(0) {
								} else {
									v141 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 2, 1))) = uint8(v141)
									v143 = int32(3)
									v144 = v109 - v143
									v146 = v108 + v143
									if v146&v143 == v141 {
										v160 = v146
										v161 = v144
										if base.Ui32(int32(4)) <= base.Ui32(v161) {
											v166 = v161 & int32(-4)
											if v166 != 0 {
												base.MemoryFill(m, v160, int32(0), v166)
											} else {
											}
											v172 = v160 + v166
											v173 = v161 & int32(3)
										} else {
											v172 = v160
											v173 = v161
										}
										if v173 == int32(0) {
										} else {
											if v173 == int32(0) {
											} else {
												base.MemoryFill(m, v172, int32(0), v173)
											}
										}
										v181 = base.AtomicFence(m)
									} else {
										if v144 == int32(0) {
										} else {
											v153 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 3, 1))) = uint8(v153)
											v155 = int32(4)
											v160 = v108 + v155
											v161 = v109 - v155
											if base.Ui32(int32(4)) <= base.Ui32(v161) {
												v166 = v161 & int32(-4)
												if v166 != 0 {
													base.MemoryFill(m, v160, int32(0), v166)
												} else {
												}
												v172 = v160 + v166
												v173 = v161 & int32(3)
											} else {
												v172 = v160
												v173 = v161
											}
											if v173 == int32(0) {
											} else {
												if v173 == int32(0) {
												} else {
													base.MemoryFill(m, v172, int32(0), v173)
												}
											}
											v181 = base.AtomicFence(m)
										}
									}
								}
							}
						}
					}
				}
			}
			v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1120, 4)))
			if v186 != 0 {
				F_wolfSSL_Free(m, v186)
				mBase = m.M
				v188 = m.ExcPending
				if v188 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1120, 4))) = int32(0)
					F_wolfSSL_Free(m, l0)
					mBase = m.M
					v196 = m.ExcPending
					if v196 != 0 {
						return
					} else {
						return
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1120, 4))) = int32(0)
				F_wolfSSL_Free(m, l0)
				mBase = m.M
				v196 = m.ExcPending
				if v196 != 0 {
					return
				} else {
					return
				}
			}
		} else {
			F_wolfSSL_Free(m, l0)
			mBase = m.M
			v196 = m.ExcPending
			if v196 != 0 {
				return
			} else {
				return
			}
		}
	} else {
		return
	}
}
func F_find_set_from_flags(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32) int64 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int64
	_ = v11
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v184 int32
	_ = v184
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v213 int32
	_ = v213
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v243 int32
	_ = v243
	var v260 int32
	_ = v260
	var v291 int32
	_ = v291
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v361 int32
	_ = v361
	var v366 int32
	_ = v366
	var v471 int32
	_ = v471
	var v483 int32
	_ = v483
	var v487 int32
	_ = v487
	var v510 int32
	_ = v510
	var v523 int32
	_ = v523
	var v527 int32
	_ = v527
	var v529 int64
	_ = v529
	var v530 int64
	_ = v530
	var v531 int32
	_ = v531
	var v534 int32
	_ = v534
	var v541 int64
	_ = v541
	var v546 int32
	_ = v546
	var v551 int32
	_ = v551
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v558 int32
	_ = v558
	var v572 int32
	_ = v572
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v583 int32
	_ = v583
	var v586 int32
	_ = v586
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v601 int32
	_ = v601
	var v608 int32
	_ = v608
	var v611 int32
	_ = v611
	var v625 int32
	_ = v625
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v637 int32
	_ = v637
	var v688 int32
	_ = v688
	var v691 int32
	_ = v691
	var v705 int32
	_ = v705
	var v707 int32
	_ = v707
	var v716 int32
	_ = v716
	var v728 int32
	_ = v728
	var v731 int32
	_ = v731
	var v745 int32
	_ = v745
	var v752 int32
	_ = v752
	var v755 int32
	_ = v755
	var v757 int32
	_ = v757
	var v775 int32
	_ = v775
	var v792 int32
	_ = v792
	var v823 int32
	_ = v823
	var v836 int32
	_ = v836
	var v840 int32
	_ = v840
	var v876 int32
	_ = v876
	var v879 int32
	_ = v879
	var v880 int32
	_ = v880
	var v893 int32
	_ = v893
	var v898 int32
	_ = v898
	var v1003 int32
	_ = v1003
	var v1015 int32
	_ = v1015
	var v1019 int32
	_ = v1019
	var v1042 int32
	_ = v1042
	var v1056 int64
	_ = v1056
	var v1057 int64
	_ = v1057
	var v1058 int32
	_ = v1058
	var v1060 int32
	_ = v1060
	var v1062 int32
	_ = v1062
	var v1066 int32
	_ = v1066
	var v1069 int32
	_ = v1069
	var v1071 int32
	_ = v1071
	var v1085 int32
	_ = v1085
	var v1088 int32
	_ = v1088
	var v1089 int32
	_ = v1089
	var v1096 int32
	_ = v1096
	var v1099 int32
	_ = v1099
	var v1105 int32
	_ = v1105
	var v1107 int32
	_ = v1107
	var v1114 int32
	_ = v1114
	var v1121 int32
	_ = v1121
	var v1124 int32
	_ = v1124
	var v1138 int32
	_ = v1138
	var v1142 int32
	_ = v1142
	var v1143 int32
	_ = v1143
	var v1145 int32
	_ = v1145
	var v1147 int32
	_ = v1147
	var v1150 int32
	_ = v1150
	var v1201 int32
	_ = v1201
	var v1204 int32
	_ = v1204
	var v1218 int32
	_ = v1218
	var v1220 int32
	_ = v1220
	var v1229 int32
	_ = v1229
	var v1241 int32
	_ = v1241
	var v1244 int32
	_ = v1244
	var v1258 int32
	_ = v1258
	var v1265 int32
	_ = v1265
	var v1268 int32
	_ = v1268
	var v1270 int32
	_ = v1270
	var v1288 int32
	_ = v1288
	var v1305 int32
	_ = v1305
	var v1336 int32
	_ = v1336
	var v1349 int32
	_ = v1349
	var v1353 int32
	_ = v1353
	var v1389 int32
	_ = v1389
	var v1392 int32
	_ = v1392
	var v1393 int32
	_ = v1393
	var v1406 int32
	_ = v1406
	var v1411 int32
	_ = v1411
	var v1516 int32
	_ = v1516
	var v1528 int32
	_ = v1528
	var v1532 int32
	_ = v1532
	var v1555 int32
	_ = v1555
	var v1566 int32
	_ = v1566
	var v1572 int64
	_ = v1572
	var v1573 int64
	_ = v1573
	var v1574 int32
	_ = v1574
	var v1589 int64
	_ = v1589
	var v1590 int64
	_ = v1590
	var v1591 int32
	_ = v1591
	var v1593 int64
	_ = v1593
	var v1600 int64
	_ = v1600
	v9 = int32(0)
	v11 = int64(0)
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v9
	if l5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = l4
	v23 = v17 + int32(12)
	v25 = l4 + l5
	v26 = int32(0)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v40 == v26 {
		v510 = v26
		goto L7
	} else {
		goto L8
	}
L2:
	;
	v1600 = l2
	goto L3
L3:
	;
	m.G0 = v17 + int32(16)
	return v1600
L4:
	;
	if v1591 != 0 {
		goto L302
	} else {
		goto L303
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v1566
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v25 - v1566
	v1589 = v1572
	v1590 = v1573
	v1591 = v1574
	goto L4
L6:
	;
	if v510 == int32(0) {
		goto L98
	} else {
		goto L99
	}
L7:
	;
	goto L6
L8:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	if v44 == int32(0) {
		v510 = v26
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	if base.Ui32(v51) < base.Ui32(v25) {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v487
	v510 = v483 + int32(1)
	goto L7
L11:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	if v471 == v25 {
		v510 = v26
		goto L7
	} else {
		goto L95
	}
L13:
	;
	if v291 != 0 {
		goto L11
	} else {
		goto L88
	}
L14:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522060, 0, 4)))
	v60 = v44
	v62 = v26
	v69 = v26
	goto L17
L15:
	;
	goto L16
L16:
	;
	goto L62
L17:
	;
	goto L22
L18:
	;
	goto L13
L19:
	;
	if v184 != 0 {
		goto L37
	} else {
		goto L38
	}
L20:
	;
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
	v175 = v156
	v184 = v173
	goto L19
L21:
	;
	v156 = v25
	v159 = v60 + (v25 - v51)
	goto L20
L22:
	;
	v76 = v51
	v79 = v60
	goto L25
L25:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))))
	switch v93 - int32(44) {
	case 0, 17:
		v156 = v76
		v159 = v79
		goto L20
	default:
		goto L27
	}
L27:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v93)), 0, 1))))
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))))
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v98)), 0, 1))))
	if v97 != v100 {
		v175 = v76
		v184 = v98
		goto L19
	} else {
		goto L28
	}
L28:
	;
	v102 = int32(1)
	v105 = v76 + v102
	if v105 != v25 {
		v76 = v105
		v79 = v79 + v102
		goto L25
	} else {
		goto L29
	}
L29:
	;
	goto L21
L34:
	;
	v304 = v69 + int32(1)
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v304<<(uint(int32(2))%32))), 0, 4)))
	if v308 != 0 {
		v60 = v308
		v62 = v291
		v69 = v304
		goto L17
	} else {
		goto L60
	}
L35:
	;
	goto L56
L36:
	;
	v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))))
	switch v260 - int32(44) {
	case 0, 17:
		v291 = v62
		goto L34
	default:
		goto L35
	}
L37:
	;
	if base.Ui32(v175) < base.Ui32(v25) {
		v291 = v62
		goto L34
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	if base.Ui32(v25) <= base.Ui32(v175) {
		v225 = v175
		goto L42
	} else {
		goto L43
	}
L40:
	;
	v243 = v175
	goto L36
L42:
	;
	v483 = v69
	v487 = v225
	goto L10
L43:
	;
	v196 = v175
	v199 = v25 - v175
	goto L44
L44:
	;
	v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 1))))
	if v213 != int32(32) {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	v483 = v69
	v487 = v25
	goto L10
L46:
	;
	goto L50
L47:
	;
	goto L48
L48:
	;
	v220 = int32(1)
	v223 = v199 - v220
	if v223 != 0 {
		v196 = v196 + v220
		v199 = v223
		goto L44
	} else {
		goto L55
	}
L49:
	;
	if base.Ui32(v196) < base.Ui32(v25) {
		v291 = v62
		goto L34
	} else {
		goto L54
	}
L50:
	;
	switch v213 - int32(44) {
	case 0, 17:
		v225 = v196
		goto L42
	default:
		goto L49
	}
L54:
	;
	v243 = v196
	goto L36
L55:
	;
	goto L45
L56:
	;
	goto L58
L58:
	;
	if v184 != 0 {
		v291 = v62
		goto L34
	} else {
		goto L59
	}
L59:
	;
	v291 = v62 + int32(1)
	goto L34
L60:
	;
	goto L18
L62:
	;
	goto L63
L63:
	;
	goto L71
L71:
	;
	v344 = v43 + int32(4)
	v347 = v44
	v348 = v26
	goto L74
L74:
	;
	v361 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 0, 1))))
	if v361 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	v510 = v26
	goto L7
L76:
	;
	v483 = v348
	v487 = v51
	goto L10
L77:
	;
	goto L78
L78:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 4)))
	if v366 != 0 {
		v344 = v344 + int32(4)
		v347 = v366
		v348 = v348 + int32(1)
		goto L74
	} else {
		goto L79
	}
L79:
	;
	goto L75
L88:
	;
	v510 = v26
	goto L7
L95:
	;
	v510 = int32(-1)
	goto L7
L98:
	;
	v1566 = l4
	v1572 = v11
	v1573 = v11
	v1574 = v9
	goto L5
L99:
	;
	goto L100
L100:
	;
	v523 = l4
	v527 = v510
	v529 = v11
	v530 = v11
	v531 = v9
	goto L101
L101:
	;
	if l1 == v527 {
		goto L104
	} else {
		goto L105
	}
L102:
	;
	v1566 = v1066
	v1572 = v1056
	v1573 = v1057
	v1574 = v1058
	goto L5
L103:
	;
	v1060 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	if base.Ui32(v25) <= base.Ui32(v1060) {
		v1589 = v1056
		v1590 = v1057
		v1591 = v1058
		goto L4
	} else {
		goto L207
	}
L104:
	;
	v534 = int32(1)
	if v531 == int32(0) {
		v1056 = v529
		v1057 = v530
		v1058 = v534
		goto L103
	} else {
		goto L107
	}
L105:
	;
	goto L106
L106:
	;
	v541 = int64(1) << (uint(base.I64_extend_i32_u(v527-int32(1))) % 64)
	if v541&(v529|v530) != int64(0) {
		v1566 = v523
		v1572 = v529
		v1573 = v530
		v1574 = v531
		goto L5
	} else {
		goto L108
	}
L107:
	;
	v1566 = v523
	v1572 = v529
	v1573 = v530
	v1574 = v534
	goto L5
L108:
	;
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	if base.Ui32(v25) <= base.Ui32(v546) {
		v1566 = v523
		v1572 = v529
		v1573 = v530
		v1574 = v531
		goto L5
	} else {
		goto L109
	}
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v546 + int32(1)
	v551 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 0, 1))))
	if v551 != int32(61) {
		v1566 = v523
		v1572 = v529
		v1573 = v530
		v1574 = v531
		goto L5
	} else {
		goto L110
	}
L110:
	;
	v555 = v17 + int32(12)
	v556 = int32(18541908)
	v558 = int32(0)
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18541908, 0, 4)))
	if v572 == v558 {
		v1042 = v558
		goto L115
	} else {
		goto L116
	}
L111:
	;
	v1056 = v529
	v1057 = v530 | v541
	v1058 = v531
	goto L103
L112:
	;
	if l3&v541 == int64(0) {
		goto L111
	} else {
		goto L206
	}
L113:
	;
	v1056 = v529 | v541
	v1057 = v530
	v1058 = v531
	goto L103
L114:
	;
	switch v1042 {
	case 0:
		v1566 = v523
		v1572 = v529
		v1573 = v530
		v1574 = v531
		goto L5
	case 1:
		goto L111
	case 2:
		goto L113
	default:
		goto L112
	}
L115:
	;
	goto L114
L116:
	;
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18541908, 8, 4)))
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 0, 4)))
	if v576 == int32(0) {
		v1042 = v558
		goto L115
	} else {
		goto L117
	}
L117:
	;
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 0, 4)))
	if base.Ui32(v583) < base.Ui32(v25) {
		goto L122
	} else {
		goto L123
	}
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 0, 4))) = v1019
	v1042 = v1015 + int32(1)
	goto L115
L119:
	;
	v1003 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 0, 4)))
	if v1003 == v25 {
		v1042 = v558
		goto L115
	} else {
		goto L203
	}
L121:
	;
	if v823 != 0 {
		goto L119
	} else {
		goto L196
	}
L122:
	;
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522060, 0, 4)))
	v592 = v576
	v594 = v558
	v601 = v558
	goto L125
L123:
	;
	goto L124
L124:
	;
	goto L170
L125:
	;
	goto L130
L126:
	;
	goto L121
L127:
	;
	if v716 != 0 {
		goto L145
	} else {
		goto L146
	}
L128:
	;
	v705 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691)), 0, 1))))
	v707 = v688
	v716 = v705
	goto L127
L129:
	;
	v688 = v25
	v691 = v592 + (v25 - v583)
	goto L128
L130:
	;
	v608 = v583
	v611 = v592
	goto L133
L133:
	;
	v625 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 0, 1))))
	switch v625 - int32(44) {
	case 0, 17:
		v688 = v608
		v691 = v611
		goto L128
	default:
		goto L135
	}
L135:
	;
	v629 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586+v625)), 0, 1))))
	v630 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v611)), 0, 1))))
	v632 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586+v630)), 0, 1))))
	if v629 != v632 {
		v707 = v608
		v716 = v630
		goto L127
	} else {
		goto L136
	}
L136:
	;
	v634 = int32(1)
	v637 = v608 + v634
	if v637 != v25 {
		v608 = v637
		v611 = v611 + v634
		goto L133
	} else {
		goto L137
	}
L137:
	;
	goto L129
L142:
	;
	v836 = v601 + int32(1)
	v840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575+v836<<(uint(int32(2))%32))), 0, 4)))
	if v840 != 0 {
		v592 = v840
		v594 = v823
		v601 = v836
		goto L125
	} else {
		goto L168
	}
L143:
	;
	goto L164
L144:
	;
	v792 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775)), 0, 1))))
	switch v792 - int32(44) {
	case 0, 17:
		v823 = v594
		goto L142
	default:
		goto L143
	}
L145:
	;
	if base.Ui32(v707) < base.Ui32(v25) {
		v823 = v594
		goto L142
	} else {
		goto L148
	}
L146:
	;
	goto L147
L147:
	;
	if base.Ui32(v25) <= base.Ui32(v707) {
		v757 = v707
		goto L150
	} else {
		goto L151
	}
L148:
	;
	v775 = v707
	goto L144
L150:
	;
	v1015 = v601
	v1019 = v757
	goto L118
L151:
	;
	v728 = v707
	v731 = v25 - v707
	goto L152
L152:
	;
	v745 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728)), 0, 1))))
	if v745 != int32(32) {
		goto L154
	} else {
		goto L155
	}
L153:
	;
	v1015 = v601
	v1019 = v25
	goto L118
L154:
	;
	goto L158
L155:
	;
	goto L156
L156:
	;
	v752 = int32(1)
	v755 = v731 - v752
	if v755 != 0 {
		v728 = v728 + v752
		v731 = v755
		goto L152
	} else {
		goto L163
	}
L157:
	;
	if base.Ui32(v728) < base.Ui32(v25) {
		v823 = v594
		goto L142
	} else {
		goto L162
	}
L158:
	;
	switch v745 - int32(44) {
	case 0, 17:
		v757 = v728
		goto L150
	default:
		goto L157
	}
L162:
	;
	v775 = v728
	goto L144
L163:
	;
	goto L153
L164:
	;
	goto L166
L166:
	;
	if v716 != 0 {
		v823 = v594
		goto L142
	} else {
		goto L167
	}
L167:
	;
	v823 = v594 + int32(1)
	goto L142
L168:
	;
	goto L126
L170:
	;
	goto L171
L171:
	;
	goto L179
L179:
	;
	v876 = v575 + int32(4)
	v879 = v576
	v880 = v558
	goto L182
L182:
	;
	v893 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v879)), 0, 1))))
	if v893 == int32(0) {
		goto L184
	} else {
		goto L185
	}
L183:
	;
	v1042 = v558
	goto L115
L184:
	;
	v1015 = v880
	v1019 = v583
	goto L118
L185:
	;
	goto L186
L186:
	;
	v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v876)), 0, 4)))
	if v898 != 0 {
		v876 = v876 + int32(4)
		v879 = v898
		v880 = v880 + int32(1)
		goto L182
	} else {
		goto L187
	}
L187:
	;
	goto L183
L196:
	;
	v1042 = v558
	goto L115
L203:
	;
	v1042 = int32(-1)
	goto L115
L206:
	;
	v1056 = v529 | v541
	v1057 = v530
	v1058 = v531
	goto L103
L207:
	;
	v1062 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 0, 1))))
	if v1062 != int32(44) {
		v1566 = v523
		v1572 = v1056
		v1573 = v1057
		v1574 = v1058
		goto L5
	} else {
		goto L208
	}
L208:
	;
	v1066 = v1060 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v1066
	v1069 = v17 + int32(12)
	v1071 = int32(0)
	v1085 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v1085 == v1071 {
		v1555 = v1071
		goto L210
	} else {
		goto L211
	}
L209:
	;
	if v1555 != 0 {
		v523 = v1066
		v527 = v1555
		v529 = v1056
		v530 = v1057
		v531 = v1058
		goto L101
	} else {
		goto L301
	}
L210:
	;
	goto L209
L211:
	;
	v1088 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1089 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088)), 0, 4)))
	if v1089 == int32(0) {
		v1555 = v1071
		goto L210
	} else {
		goto L212
	}
L212:
	;
	v1096 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1069)), 0, 4)))
	if base.Ui32(v1096) < base.Ui32(v25) {
		goto L217
	} else {
		goto L218
	}
L213:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1069)), 0, 4))) = v1532
	v1555 = v1528 + int32(1)
	goto L210
L214:
	;
	v1516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1069)), 0, 4)))
	if v1516 == v25 {
		v1555 = v1071
		goto L210
	} else {
		goto L298
	}
L216:
	;
	if v1336 != 0 {
		goto L214
	} else {
		goto L291
	}
L217:
	;
	v1099 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522060, 0, 4)))
	v1105 = v1089
	v1107 = v1071
	v1114 = v1071
	goto L220
L218:
	;
	goto L219
L219:
	;
	goto L265
L220:
	;
	goto L225
L221:
	;
	goto L216
L222:
	;
	if v1229 != 0 {
		goto L240
	} else {
		goto L241
	}
L223:
	;
	v1218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1204)), 0, 1))))
	v1220 = v1201
	v1229 = v1218
	goto L222
L224:
	;
	v1201 = v25
	v1204 = v1105 + (v25 - v1096)
	goto L223
L225:
	;
	v1121 = v1096
	v1124 = v1105
	goto L228
L228:
	;
	v1138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1121)), 0, 1))))
	switch v1138 - int32(44) {
	case 0, 17:
		v1201 = v1121
		v1204 = v1124
		goto L223
	default:
		goto L230
	}
L230:
	;
	v1142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1099+v1138)), 0, 1))))
	v1143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1124)), 0, 1))))
	v1145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1099+v1143)), 0, 1))))
	if v1142 != v1145 {
		v1220 = v1121
		v1229 = v1143
		goto L222
	} else {
		goto L231
	}
L231:
	;
	v1147 = int32(1)
	v1150 = v1121 + v1147
	if v1150 != v25 {
		v1121 = v1150
		v1124 = v1124 + v1147
		goto L228
	} else {
		goto L232
	}
L232:
	;
	goto L224
L237:
	;
	v1349 = v1114 + int32(1)
	v1353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088+v1349<<(uint(int32(2))%32))), 0, 4)))
	if v1353 != 0 {
		v1105 = v1353
		v1107 = v1336
		v1114 = v1349
		goto L220
	} else {
		goto L263
	}
L238:
	;
	goto L259
L239:
	;
	v1305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1288)), 0, 1))))
	switch v1305 - int32(44) {
	case 0, 17:
		v1336 = v1107
		goto L237
	default:
		goto L238
	}
L240:
	;
	if base.Ui32(v1220) < base.Ui32(v25) {
		v1336 = v1107
		goto L237
	} else {
		goto L243
	}
L241:
	;
	goto L242
L242:
	;
	if base.Ui32(v25) <= base.Ui32(v1220) {
		v1270 = v1220
		goto L245
	} else {
		goto L246
	}
L243:
	;
	v1288 = v1220
	goto L239
L245:
	;
	v1528 = v1114
	v1532 = v1270
	goto L213
L246:
	;
	v1241 = v1220
	v1244 = v25 - v1220
	goto L247
L247:
	;
	v1258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1241)), 0, 1))))
	if v1258 != int32(32) {
		goto L249
	} else {
		goto L250
	}
L248:
	;
	v1528 = v1114
	v1532 = v25
	goto L213
L249:
	;
	goto L253
L250:
	;
	goto L251
L251:
	;
	v1265 = int32(1)
	v1268 = v1244 - v1265
	if v1268 != 0 {
		v1241 = v1241 + v1265
		v1244 = v1268
		goto L247
	} else {
		goto L258
	}
L252:
	;
	if base.Ui32(v1241) < base.Ui32(v25) {
		v1336 = v1107
		goto L237
	} else {
		goto L257
	}
L253:
	;
	switch v1258 - int32(44) {
	case 0, 17:
		v1270 = v1241
		goto L245
	default:
		goto L252
	}
L257:
	;
	v1288 = v1241
	goto L239
L258:
	;
	goto L248
L259:
	;
	goto L261
L261:
	;
	if v1229 != 0 {
		v1336 = v1107
		goto L237
	} else {
		goto L262
	}
L262:
	;
	v1336 = v1107 + int32(1)
	goto L237
L263:
	;
	goto L221
L265:
	;
	goto L266
L266:
	;
	goto L274
L274:
	;
	v1389 = v1088 + int32(4)
	v1392 = v1089
	v1393 = v1071
	goto L277
L277:
	;
	v1406 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1392)), 0, 1))))
	if v1406 == int32(0) {
		goto L279
	} else {
		goto L280
	}
L278:
	;
	v1555 = v1071
	goto L210
L279:
	;
	v1528 = v1393
	v1532 = v1096
	goto L213
L280:
	;
	goto L281
L281:
	;
	v1411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1389)), 0, 4)))
	if v1411 != 0 {
		v1389 = v1389 + int32(4)
		v1392 = v1411
		v1393 = v1393 + int32(1)
		goto L277
	} else {
		goto L282
	}
L282:
	;
	goto L278
L291:
	;
	v1555 = v1071
	goto L210
L298:
	;
	v1555 = int32(-1)
	goto L210
L301:
	;
	goto L102
L302:
	;
	v1593 = l3
	goto L304
L303:
	;
	v1593 = l2
	goto L304
L304:
	;
	v1600 = (v1593 | v1589) & (v1590 ^ int64(-1))
	goto L3
}
func F_fold_binary(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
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
	var v172 int32
	_ = v172
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 1))))
	switch l0 - int32(2) {
	case 0:
		if v6&int32(255) == int32(7) {
		} else {
			v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))))
			if v96 == int32(7) {
				if l3 == int32(0) {
					v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					if v101 != 0 {
						v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						base.MemoryCopy(m, v102, v103, v101)
					} else {
					}
					v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 1))))
					v106 = v105
				} else {
					v106 = v6
				}
				v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v107
				v139 = v106
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))) = uint8(v139)
			} else {
				if v6&int32(255) == int32(6) {
					if l3 == int32(0) {
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v116 = int32(6)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))) = uint8(v116)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(1)
					v139 = int32(6)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))) = uint8(v139)
				} else {
					if v96 == int32(6) {
					} else {
						if l3 != 0 {
							v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v123 + int32(1)
						} else {
							v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							v130 = int32(2)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+v128)), 0, 1))) = uint8(v130)
						}
						v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v132 + v133 + int32(1)
						v139 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))) = uint8(v139)
					}
				}
			}
		}
		v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
		v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v143 | v144
		v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
		v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v147 | v148
		v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v151 | v152
		v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
		v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v155 | v156
		v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
		v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v159 | v160
		v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
		v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v163 | v164
		v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
		v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v167 | v168
		v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
		v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))) = v171 | v172
		return
	case 1:
		if v6&int32(255) == int32(7) {
		} else {
			v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))))
			if v179 == int32(7) {
				if l3 != 0 {
					v188 = v6
				} else {
					v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					if v182 != 0 {
						v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						base.MemoryCopy(m, v183, v184, v182)
					} else {
					}
					v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 1))))
					v188 = v186
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))) = uint8(v188)
				v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v190
			} else {
				if v6&int32(255) == int32(6) {
					switch v179 {
					case 0:
						if l3 != 0 {
							v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v196 + int32(1)
						} else {
							v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							v203 = int32(4)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+v201)), 0, 1))) = uint8(v203)
						}
						v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v205 + int32(1)
					default:
						if l3 != 0 {
						} else {
							v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 3, 1))))
							v217 = v215 ^ int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 3, 1))) = uint8(v217)
						}
					case 6:
						v209 = int32(7)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))) = uint8(v209)
						if l3 != 0 {
						} else {
							v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v212 = int32(7)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 1))) = uint8(v212)
						}
					}
				} else {
					if v179 == int32(6) {
						if l3 != 0 {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))) = uint8(v6)
							v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v222
							v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))))
							switch v225 {
							case 0:
								if l3 != 0 {
									v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v226 + int32(1)
								} else {
									v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									v233 = int32(4)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230+v231)), 0, 1))) = uint8(v233)
								}
								v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v235 + int32(1)
							default:
								if l3 != 0 {
								} else {
									v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 3, 1))))
									v250 = v248 ^ int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 3, 1))) = uint8(v250)
								}
							case 6, 7:
								v240 = int32(7)
								if v225 == v240 {
									v243 = int32(6)
								} else {
									v243 = v240
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))) = uint8(v243)
								if l3 != 0 {
								} else {
									v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 1))) = uint8(v243)
								}
							}
						} else {
							v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							if v254 != 0 {
								v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								base.MemoryCopy(m, v255, v256, v254)
							} else {
							}
							v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v258
							v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))) = uint8(v260)
							v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))))
							switch v264 {
							case 0:
								v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v272 = int32(4)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269+v270)), 0, 1))) = uint8(v272)
								v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v274 + int32(1)
							default:
								v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v287 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 3, 1))))
								v289 = v287 ^ int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 3, 1))) = uint8(v289)
							case 6, 7:
								v279 = int32(7)
								if v264 == v279 {
									v282 = int32(6)
								} else {
									v282 = v279
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))) = uint8(v282)
								v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 1))) = uint8(v282)
							}
						}
					} else {
						if l3 != 0 {
							v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v293 + int32(1)
						} else {
							v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							v300 = int32(3)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297+v298)), 0, 1))) = uint8(v300)
						}
						v302 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))) = uint8(v302)
						v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v304 + v305 + int32(1)
					}
				}
			}
		}
		v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
		v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v312 ^ v313
		v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
		v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v316 ^ v317
		v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v320 ^ v321
		v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
		v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v324 ^ v325
		v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
		v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v328 ^ v329
		v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
		v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v332 ^ v333
		v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
		v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v336 ^ v337
		v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
		v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))) = v340 ^ v341
		return
	default:
		if v6&int32(255) == int32(6) {
		} else {
			v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))))
			if v13 == int32(6) {
				if l3 == int32(0) {
					v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					if v18 != 0 {
						v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						base.MemoryCopy(m, v19, v20, v18)
					} else {
					}
					v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 1))))
					v23 = v22
				} else {
					v23 = v6
				}
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v24
				v56 = v23
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))) = uint8(v56)
			} else {
				if v6&int32(255) == int32(7) {
					if l3 == int32(0) {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v33 = int32(7)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v33)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(1)
					v56 = int32(7)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))) = uint8(v56)
				} else {
					if v13 == int32(7) {
					} else {
						if l3 != 0 {
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v40 + int32(1)
						} else {
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							v47 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+v45)), 0, 1))) = uint8(v47)
						}
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v49 + v50 + int32(1)
						v56 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))) = uint8(v56)
					}
				}
			}
		}
		v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
		v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v60 & v61
		v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
		v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v64 & v65
		v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v68 & v69
		v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
		v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v72 & v73
		v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
		v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v76 & v77
		v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
		v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v80 & v81
		v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
		v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v84 & v85
		v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
		v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))) = v88 & v89
		return
	}
}
func F_fopen(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v22 int32
	_ = v22
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v47 int32
	_ = v47
	var v85 int32
	_ = v85
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v239 int32
	_ = v239
	v8 = int32(8708906)
	v9 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	goto L8
L1:
	;
	return v239
L2:
	;
	v239 = int32(0)
	goto L1
L3:
	;
	if v157 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L4:
	;
	v157 = int32(0)
	goto L3
L5:
	;
	v135 = v127
	v136 = v128
	goto L31
L6:
	;
	goto L22
L8:
	;
	goto L9
L9:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8708906, 0, 1))))
	if v22 == v9&int32(255) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v127 = v8
	v128 = int32(4)
	goto L5
L11:
	;
	goto L12
L12:
	;
	v31 = int32(8708907)
	goto L13
L13:
	;
	goto L14
L14:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8708907, 0, 1))))
	if v38 == v9&int32(255) {
		v127 = v31
		v128 = int32(3)
		goto L5
	} else {
		goto L15
	}
L15:
	;
	v47 = int32(8708908)
	goto L6
L22:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8708908, 0, 1))))
	if v85 == v9&int32(255) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	goto L30
L24:
	;
	goto L23
L30:
	;
	v127 = v47
	v128 = int32(2)
	goto L5
L31:
	;
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))))
	if v9&int32(255) == v138 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	goto L4
L33:
	;
	v157 = v135
	goto L3
L34:
	;
	goto L35
L35:
	;
	v140 = int32(1)
	v143 = v136 - v140
	if v143 != 0 {
		v135 = v135 + v140
		v136 = v143
		goto L31
	} else {
		goto L36
	}
L36:
	;
	goto L32
L37:
	;
	v160 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4))) = int32(28)
	goto L2
L38:
	;
	goto L39
L39:
	;
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v171 = base.B2i32(v169 == int32(114))
	if v169 == int32(114) {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v197 = m.G0
	v199 = v197 - int32(16)
	m.G0 = v199
	v204 = m.G1
	v206 = v204 + int32(328)
	v209 = F___wasilibc_find_relpath_alloc(m, l0, v199+int32(12), v206, v204+int32(332))
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L60
	} else {
		goto L61
	}
L41:
	;
	v172 = int32(67108864)
	goto L43
L42:
	;
	v172 = int32(268435456)
	goto L43
L43:
	;
	v174 = F_strchr(m, l1, int32(43))
	mBase = m.M
	if v174 != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v175 = int32(335544320)
	goto L46
L45:
	;
	v175 = v172
	goto L46
L46:
	;
	v179 = F_strchr(m, l1, int32(120))
	mBase = m.M
	if v179 != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v180 = v175 | int32(16384)
	goto L49
L48:
	;
	v180 = v175
	goto L49
L49:
	;
	v184 = F_strchr(m, l1, int32(101))
	mBase = m.M
	if v184 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v185 = v180 | int32(1073741824)
	goto L52
L51:
	;
	v185 = v180
	goto L52
L52:
	;
	if v169 == int32(114) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v188 = v185
	goto L55
L54:
	;
	v188 = v185 | int32(4096)
	goto L55
L55:
	;
	if v169 == int32(119) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v193 = v188 | int32(32768)
	goto L58
L57:
	;
	v193 = v188
	goto L58
L58:
	;
	goto L40
L59:
	;
	m.G0 = v199 + int32(16)
	if v220 < int32(0) {
		v239 = int32(0)
		goto L1
	} else {
		goto L65
	}
L60:
	;
	return int32(0)
L61:
	;
	if v209 == int32(-1) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v215 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 4))) = int32(44)
	v220 = int32(-1)
	goto L59
L63:
	;
	goto L64
L64:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4)))
	v219 = F___wasilibc_nocwd_openat_nomode(m, v209, v218, v193|base.B2i32(v169 == int32(97)))
	mBase = m.M
	v220 = v219
	goto L59
L65:
	;
	v226 = F___fdopen(m, v220, l1)
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L60
	} else {
		goto L66
	}
L66:
	;
	if v226 != 0 {
		v239 = v226
		goto L1
	} else {
		goto L67
	}
L67:
	;
	v228 = F___wrap_close(m, v220)
	mBase = m.M
	goto L2
}
func F_fputc(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	v1 = l0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	if int32(0) <= v5 {
		if v5 == int32(0) {
			v35 = base.AtomicRmwCmpxchg32(m, l1, int32(72), int32(0), int32(1073741823))
			if v35 != 0 {
				v40 = m.G1
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+int32(4))), 0, 4)))
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 20, 4)))
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
				if v44 == v45&int32(-1073741825) {
				} else {
					v52 = l1 + int32(72)
					v53 = int32(0)
					v55 = base.AtomicRmwCmpxchg32(m, v52, v53, v53, v44)
					if v55 == v53 {
					} else {
						v58 = int32(0)
						v60 = v44 | int32(1073741824)
						v62 = base.AtomicRmwCmpxchg32(m, v52, v58, v58, v60)
						if v62 == v58 {
						} else {
							v65 = v62
							for {
								if v65&int32(1073741824) != 0 {
									v77 = v65
									F___wait(m, v52, int32(0), v77)
									mBase = m.M
								} else {
									v73 = v65 | int32(1073741824)
									v75 = base.AtomicRmwCmpxchg32(m, v52, int32(0), v65, v73)
									if v75 != v65 {
									} else {
										v77 = v73
										F___wait(m, v52, int32(0), v77)
										mBase = m.M
									}
								}
								v81 = int32(0)
								v83 = base.AtomicRmwCmpxchg32(m, v52, v81, v81, v60)
								if v83 != 0 {
									v65 = v83
									continue
								} else {
									break
								}
								break
							}
						}
					}
				}
			} else {
			}
			v96 = v1 & int32(255)
			v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
			if v96 == v97 {
				v107 = F___overflow(m, l1, v96)
				mBase = m.M
				v108 = m.ExcPending
				if v108 != 0 {
					return
				} else {
					v111 = l1 + int32(72)
					for {
						v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
						v117 = int32(0)
						v119 = base.AtomicRmwCmpxchg32(m, v111, v117, v116, v117)
						if v116 != v119 {
							continue
						} else {
							break
						}
						break
					}
					if v116&int32(1073741824) != 0 {
						F___wasilibc_futex_wake_wasix(m, v111, int32(1))
						mBase = m.M
					} else {
					}
					return
				}
			} else {
				v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				if v99 == v100 {
					v107 = F___overflow(m, l1, v96)
					mBase = m.M
					v108 = m.ExcPending
					if v108 != 0 {
						return
					} else {
						v111 = l1 + int32(72)
						for {
							v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
							v117 = int32(0)
							v119 = base.AtomicRmwCmpxchg32(m, v111, v117, v116, v117)
							if v116 != v119 {
								continue
							} else {
								break
							}
							break
						}
						if v116&int32(1073741824) != 0 {
							F___wasilibc_futex_wake_wasix(m, v111, int32(1))
							mBase = m.M
						} else {
						}
						return
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v99 + int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))) = uint8(v1)
					v111 = l1 + int32(72)
					for {
						v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
						v117 = int32(0)
						v119 = base.AtomicRmwCmpxchg32(m, v111, v117, v116, v117)
						if v116 != v119 {
							continue
						} else {
							break
						}
						break
					}
					if v116&int32(1073741824) != 0 {
						F___wasilibc_futex_wake_wasix(m, v111, int32(1))
						mBase = m.M
					} else {
					}
					return
				}
			}
		} else {
			v10 = m.G1
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(4))), 0, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4)))
			if v14 != v5&int32(1073741823) {
				v35 = base.AtomicRmwCmpxchg32(m, l1, int32(72), int32(0), int32(1073741823))
				if v35 != 0 {
					v40 = m.G1
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+int32(4))), 0, 4)))
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 20, 4)))
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
					if v44 == v45&int32(-1073741825) {
					} else {
						v52 = l1 + int32(72)
						v53 = int32(0)
						v55 = base.AtomicRmwCmpxchg32(m, v52, v53, v53, v44)
						if v55 == v53 {
						} else {
							v58 = int32(0)
							v60 = v44 | int32(1073741824)
							v62 = base.AtomicRmwCmpxchg32(m, v52, v58, v58, v60)
							if v62 == v58 {
							} else {
								v65 = v62
								for {
									if v65&int32(1073741824) != 0 {
										v77 = v65
										F___wait(m, v52, int32(0), v77)
										mBase = m.M
									} else {
										v73 = v65 | int32(1073741824)
										v75 = base.AtomicRmwCmpxchg32(m, v52, int32(0), v65, v73)
										if v75 != v65 {
										} else {
											v77 = v73
											F___wait(m, v52, int32(0), v77)
											mBase = m.M
										}
									}
									v81 = int32(0)
									v83 = base.AtomicRmwCmpxchg32(m, v52, v81, v81, v60)
									if v83 != 0 {
										v65 = v83
										continue
									} else {
										break
									}
									break
								}
							}
						}
					}
				} else {
				}
				v96 = v1 & int32(255)
				v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
				if v96 == v97 {
					v107 = F___overflow(m, l1, v96)
					mBase = m.M
					v108 = m.ExcPending
					if v108 != 0 {
						return
					} else {
						v111 = l1 + int32(72)
						for {
							v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
							v117 = int32(0)
							v119 = base.AtomicRmwCmpxchg32(m, v111, v117, v116, v117)
							if v116 != v119 {
								continue
							} else {
								break
							}
							break
						}
						if v116&int32(1073741824) != 0 {
							F___wasilibc_futex_wake_wasix(m, v111, int32(1))
							mBase = m.M
						} else {
						}
						return
					}
				} else {
					v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					if v99 == v100 {
						v107 = F___overflow(m, l1, v96)
						mBase = m.M
						v108 = m.ExcPending
						if v108 != 0 {
							return
						} else {
							v111 = l1 + int32(72)
							for {
								v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
								v117 = int32(0)
								v119 = base.AtomicRmwCmpxchg32(m, v111, v117, v116, v117)
								if v116 != v119 {
									continue
								} else {
									break
								}
								break
							}
							if v116&int32(1073741824) != 0 {
								F___wasilibc_futex_wake_wasix(m, v111, int32(1))
								mBase = m.M
							} else {
							}
							return
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v99 + int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))) = uint8(v1)
						v111 = l1 + int32(72)
						for {
							v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
							v117 = int32(0)
							v119 = base.AtomicRmwCmpxchg32(m, v111, v117, v116, v117)
							if v116 != v119 {
								continue
							} else {
								break
							}
							break
						}
						if v116&int32(1073741824) != 0 {
							F___wasilibc_futex_wake_wasix(m, v111, int32(1))
							mBase = m.M
						} else {
						}
						return
					}
				}
			} else {
				v19 = v1 & int32(255)
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
				if v19 == v20 {
					v30 = F___overflow(m, l1, v19)
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						return
					} else {
						return
					}
				} else {
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					if v22 == v23 {
						v30 = F___overflow(m, l1, v19)
						mBase = m.M
						v31 = m.ExcPending
						if v31 != 0 {
							return
						} else {
							return
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v22 + int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))) = uint8(v1)
						return
					}
				}
			}
		}
	} else {
		v19 = v1 & int32(255)
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
		if v19 == v20 {
			v30 = F___overflow(m, l1, v19)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return
			} else {
				return
			}
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			if v22 == v23 {
				v30 = F___overflow(m, l1, v19)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return
				} else {
					return
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v22 + int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))) = uint8(v1)
				return
			}
		}
	}
}
