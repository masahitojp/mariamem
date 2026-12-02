package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_EC_KEY_new(m *base.Module) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F_wolfSSL_EC_KEY_new_ex(m, int32(0), int32(-2))
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		return v3
	}
}
func F_wolfSSL_EC_KEY_new_by_curve_name(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v60 int32
	_ = v60
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	v5 = F_wolfSSL_EC_KEY_new_ex(m, int32(0), int32(-2))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v5 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v14 = l0 - int32(1)
	if base.Ui32(v14) <= base.Ui32(int32(26)) {
		goto L9
	} else {
		goto L10
	}
L4:
	;
	goto L5
L5:
	;
	return int32(0)
L6:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	if v72 != int32(-1) {
		goto L20
	} else {
		goto L21
	}
L7:
	;
	goto L6
L8:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18535264, 0, 4)))
	if v33 == int32(0) {
		goto L7
	} else {
		goto L13
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(-1)
	v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14<<(uint(int32(1))%32)+int32(15928232))), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v23
	v31 = l0
	goto L8
L10:
	;
	goto L11
L11:
	;
	v25 = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = l0
	v28 = F_NIDToEccEnum(m, l0)
	mBase = m.M
	if v28 == v25 {
		goto L7
	} else {
		goto L12
	}
L12:
	;
	v31 = v28
	goto L8
L13:
	;
	v39 = int32(44)
	v40 = int32(0)
	goto L14
L14:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(18535224))), 0, 4)))
	if v31 == v45 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	goto L7
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v40
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(18535264))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v50
	goto L6
L17:
	;
	goto L18
L18:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(18535272))), 0, 4)))
	if v60 != 0 {
		v39 = v39 + int32(52)
		v40 = v40 + int32(1)
		goto L14
	} else {
		goto L19
	}
L19:
	;
	goto L15
L20:
	;
	return v5
L21:
	;
	goto L22
L22:
	;
	F_wolfSSL_EC_KEY_free(m, v5)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L1
	} else {
		goto L23
	}
L23:
	;
	goto L5
}
func F_wolfSSL_EC_POINT_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	if l0 != 0 {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if v3 != 0 {
			F_wc_ecc_del_point(m, v3)
			mBase = m.M
			v5 = m.ExcPending
			if v5 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
				v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if v8 != 0 {
					v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
					F_wolfSSL_Free(m, v8)
					mBase = m.M
					v11 = m.ExcPending
					if v11 != 0 {
						return
					} else {
						v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v12 != 0 {
							v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
							F_wolfSSL_Free(m, v12)
							mBase = m.M
							v15 = m.ExcPending
							if v15 != 0 {
								return
							} else {
								v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								if v16 != 0 {
									v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
									F_wolfSSL_Free(m, v16)
									mBase = m.M
									v19 = m.ExcPending
									if v19 != 0 {
										return
									} else {
										v20 = int32(0)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v20)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v20
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
										F_wolfSSL_Free(m, l0)
										mBase = m.M
										v27 = m.ExcPending
										if v27 != 0 {
											return
										} else {
											return
										}
									}
								} else {
									v20 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v20)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v20
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
									F_wolfSSL_Free(m, l0)
									mBase = m.M
									v27 = m.ExcPending
									if v27 != 0 {
										return
									} else {
										return
									}
								}
							}
						} else {
							v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							if v16 != 0 {
								v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
								F_wolfSSL_Free(m, v16)
								mBase = m.M
								v19 = m.ExcPending
								if v19 != 0 {
									return
								} else {
									v20 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v20)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v20
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
									F_wolfSSL_Free(m, l0)
									mBase = m.M
									v27 = m.ExcPending
									if v27 != 0 {
										return
									} else {
										return
									}
								}
							} else {
								v20 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v20)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v20
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
								F_wolfSSL_Free(m, l0)
								mBase = m.M
								v27 = m.ExcPending
								if v27 != 0 {
									return
								} else {
									return
								}
							}
						}
					}
				} else {
					v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v12 != 0 {
						v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
						F_wolfSSL_Free(m, v12)
						mBase = m.M
						v15 = m.ExcPending
						if v15 != 0 {
							return
						} else {
							v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							if v16 != 0 {
								v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
								F_wolfSSL_Free(m, v16)
								mBase = m.M
								v19 = m.ExcPending
								if v19 != 0 {
									return
								} else {
									v20 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v20)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v20
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
									F_wolfSSL_Free(m, l0)
									mBase = m.M
									v27 = m.ExcPending
									if v27 != 0 {
										return
									} else {
										return
									}
								}
							} else {
								v20 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v20)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v20
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
								F_wolfSSL_Free(m, l0)
								mBase = m.M
								v27 = m.ExcPending
								if v27 != 0 {
									return
								} else {
									return
								}
							}
						}
					} else {
						v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						if v16 != 0 {
							v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
							F_wolfSSL_Free(m, v16)
							mBase = m.M
							v19 = m.ExcPending
							if v19 != 0 {
								return
							} else {
								v20 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v20)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v20
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
								F_wolfSSL_Free(m, l0)
								mBase = m.M
								v27 = m.ExcPending
								if v27 != 0 {
									return
								} else {
									return
								}
							}
						} else {
							v20 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v20)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v20
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
							F_wolfSSL_Free(m, l0)
							mBase = m.M
							v27 = m.ExcPending
							if v27 != 0 {
								return
							} else {
								return
							}
						}
					}
				}
			}
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if v8 != 0 {
				v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
				F_wolfSSL_Free(m, v8)
				mBase = m.M
				v11 = m.ExcPending
				if v11 != 0 {
					return
				} else {
					v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v12 != 0 {
						v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
						F_wolfSSL_Free(m, v12)
						mBase = m.M
						v15 = m.ExcPending
						if v15 != 0 {
							return
						} else {
							v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							if v16 != 0 {
								v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
								F_wolfSSL_Free(m, v16)
								mBase = m.M
								v19 = m.ExcPending
								if v19 != 0 {
									return
								} else {
									v20 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v20)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v20
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
									F_wolfSSL_Free(m, l0)
									mBase = m.M
									v27 = m.ExcPending
									if v27 != 0 {
										return
									} else {
										return
									}
								}
							} else {
								v20 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v20)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v20
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
								F_wolfSSL_Free(m, l0)
								mBase = m.M
								v27 = m.ExcPending
								if v27 != 0 {
									return
								} else {
									return
								}
							}
						}
					} else {
						v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						if v16 != 0 {
							v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
							F_wolfSSL_Free(m, v16)
							mBase = m.M
							v19 = m.ExcPending
							if v19 != 0 {
								return
							} else {
								v20 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v20)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v20
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
								F_wolfSSL_Free(m, l0)
								mBase = m.M
								v27 = m.ExcPending
								if v27 != 0 {
									return
								} else {
									return
								}
							}
						} else {
							v20 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v20)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v20
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
							F_wolfSSL_Free(m, l0)
							mBase = m.M
							v27 = m.ExcPending
							if v27 != 0 {
								return
							} else {
								return
							}
						}
					}
				}
			} else {
				v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if v12 != 0 {
					v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
					F_wolfSSL_Free(m, v12)
					mBase = m.M
					v15 = m.ExcPending
					if v15 != 0 {
						return
					} else {
						v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						if v16 != 0 {
							v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
							F_wolfSSL_Free(m, v16)
							mBase = m.M
							v19 = m.ExcPending
							if v19 != 0 {
								return
							} else {
								v20 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v20)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v20
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
								F_wolfSSL_Free(m, l0)
								mBase = m.M
								v27 = m.ExcPending
								if v27 != 0 {
									return
								} else {
									return
								}
							}
						} else {
							v20 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v20)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v20
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
							F_wolfSSL_Free(m, l0)
							mBase = m.M
							v27 = m.ExcPending
							if v27 != 0 {
								return
							} else {
								return
							}
						}
					}
				} else {
					v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v16 != 0 {
						v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
						F_wolfSSL_Free(m, v16)
						mBase = m.M
						v19 = m.ExcPending
						if v19 != 0 {
							return
						} else {
							v20 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v20)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v20
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
							F_wolfSSL_Free(m, l0)
							mBase = m.M
							v27 = m.ExcPending
							if v27 != 0 {
								return
							} else {
								return
							}
						}
					} else {
						v20 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v20)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v20
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
						F_wolfSSL_Free(m, l0)
						mBase = m.M
						v27 = m.ExcPending
						if v27 != 0 {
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
func F_wolfSSL_EC_POINT_is_on_curve(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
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
	var v89 int32
	_ = v89
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v137 int32
	_ = v137
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169, v169__h uint64
	_, _ = v169, v169__h
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v253 int32
	_ = v253
	v4 = int32(0)
	if l0 == v4 {
		v253 = v4
		return v253
	} else {
		if l1 == int32(0) {
			v253 = v4
			return v253
		} else {
			v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))))
			if v10 == int32(0) {
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				if v13 == int32(0) {
					v253 = v4
					return v253
				} else {
					v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					if v16 != 0 {
						v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
						if v17 == int32(0) {
							v156 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v156)
							return v156
						} else {
							v20 = int32(0)
							v29 = base.B2i32(v17 == v20) | base.B2i32(v13 == v20)
							if v29 != 0 {
								v30 = int32(-98)
							} else {
								v30 = v20
							}
							v32 = base.B2i32(v17 == v13)
							if v17 == v13 {
								v33 = v30
							} else {
								v33 = int32(-98)
							}
							if v17 == v13 {
								v57 = v33
							} else {
								if v29 != 0 {
									v57 = v33
								} else {
									v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
									v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 2, 2))))
									if base.Ui32(v36) < base.Ui32(v35) {
										v57 = int32(-98)
									} else {
										if v35 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = int32(0)
										} else {
											v43 = v35 << (uint(int32(2)) % 32)
											if v43 == int32(0) {
											} else {
												v46 = int32(8)
												base.MemoryCopy(m, v13+v46, v17+v46, v43)
											}
										}
										v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 2))) = uint16(v52)
										v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 1))) = uint8(v54)
										v57 = int32(0)
									}
								}
							}
							if v57 != 0 {
								v156 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v156)
								return v156
							} else {
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								if v60 != 0 {
									v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
									if v61 == int32(0) {
										v156 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v156)
										return v156
									} else {
										v65 = v13 + int32(2060)
										v66 = int32(0)
										v75 = base.B2i32(v61 == v66) | base.B2i32(v65 == v66)
										if v75 != 0 {
											v76 = int32(-98)
										} else {
											v76 = v66
										}
										v78 = base.B2i32(v61 == v65)
										if v61 == v65 {
											v79 = v76
										} else {
											v79 = int32(-98)
										}
										if v61 == v65 {
											v103 = v79
										} else {
											if v75 != 0 {
												v103 = v79
											} else {
												v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 2))))
												v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 2, 2))))
												if base.Ui32(v82) < base.Ui32(v81) {
													v103 = int32(-98)
												} else {
													if v81 == int32(0) {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4))) = int32(0)
													} else {
														v89 = v81 << (uint(int32(2)) % 32)
														if v89 == int32(0) {
														} else {
															base.MemoryCopy(m, v13+int32(2068), v61+int32(8), v89)
														}
													}
													v98 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 2))))
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 2))) = uint16(v98)
													v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 1))) = uint8(v100)
													v103 = int32(0)
												}
											}
										}
										if v103 != 0 {
											v156 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v156)
											return v156
										} else {
											v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
											if v106 == int32(0) {
												v161 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v161)
												v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
												v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v167 = int32(0)
												v169, v169__h = 0x0, 0x0
												v171 = m.G0
												v173 = v171 - int32(496)
												m.G0 = v173
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 32, 8))) = int64(0)
												base.Simd_p_v128_store(m, v173, int32(16), v169, v169__h)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 40, 4))) = v167
												base.Simd_p_v128_store(m, v173, v167, v169, v169__h)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 32, 4))) = int32(3)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 28, 4))) = v173 + int32(48)
												if v165 == v167 {
													v245 = int32(-173)
												} else {
													if base.Ui32(v166-int32(5)) < base.Ui32(int32(-6)) {
														v245 = int32(-170)
													} else {
														if base.Ui32(v166) < base.Ui32(int32(6)) {
															v204 = v166*int32(52) + int32(18535264)
														} else {
															v204 = int32(0)
														}
														v206 = F_wc_ecc_curve_load(m, v204, v173, int32(7))
														mBase = m.M
														if v206 != 0 {
															v241 = v206
														} else {
															v207 = int32(-173)
															v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 8, 4)))
															if v208 == int32(0) {
																v241 = v207
															} else {
																v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 12, 4)))
																if v211 == int32(0) {
																	v241 = v207
																} else {
																	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 4, 4)))
																	if v214 == int32(0) {
																		v241 = v207
																	} else {
																		v217 = int32(-217)
																		v218 = F_sp_cmp(m, v165, v214)
																		mBase = m.M
																		if v218 != int32(-1) {
																			v241 = v217
																		} else {
																			v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4, 1))))
																			if v221 == int32(1) {
																				v241 = v217
																			} else {
																				v226 = F_sp_cmp(m, v165+int32(2060), v214)
																				mBase = m.M
																				if v226 != int32(-1) {
																					v241 = v217
																				} else {
																					v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 2064, 1))))
																					if v229 == int32(1) {
																						v241 = v217
																					} else {
																						v232 = int32(-170)
																						v233 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4120, 2))))
																						if v233 != int32(1) {
																							v241 = v232
																						} else {
																							v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4128, 4)))
																							if v236 != int32(1) {
																								v241 = v232
																							} else {
																								v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4124, 1))))
																								if v239 != 0 {
																									v241 = v232
																								} else {
																									v240 = F__ecc_is_point(m, v165, v211, v214)
																									mBase = m.M
																									v241 = v240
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
														F_wc_ecc_curve_free(m, v173)
														mBase = m.M
														v245 = v241
													}
												}
												m.G0 = v173 + int32(496)
												v253 = base.B2i32(v245 == int32(0))
												return v253
											} else {
												v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 4)))
												if v109 == int32(0) {
													v156 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v156)
													return v156
												} else {
													v113 = v13 + int32(4120)
													v114 = int32(0)
													v123 = base.B2i32(v109 == v114) | base.B2i32(v113 == v114)
													if v123 != 0 {
														v124 = int32(-98)
													} else {
														v124 = v114
													}
													v126 = base.B2i32(v109 == v113)
													if v109 == v113 {
														v127 = v124
													} else {
														v127 = int32(-98)
													}
													if v109 == v113 {
														v151 = v127
													} else {
														if v123 != 0 {
															v151 = v127
														} else {
															v129 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 2))))
															v130 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 2, 2))))
															if base.Ui32(v130) < base.Ui32(v129) {
																v151 = int32(-98)
															} else {
																if v129 == int32(0) {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 8, 4))) = int32(0)
																} else {
																	v137 = v129 << (uint(int32(2)) % 32)
																	if v137 == int32(0) {
																	} else {
																		base.MemoryCopy(m, v13+int32(4128), v109+int32(8), v137)
																	}
																}
																v146 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 2))))
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 2))) = uint16(v146)
																v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4, 1))) = uint8(v148)
																v151 = int32(0)
															}
														}
													}
													if v151 == int32(0) {
														v161 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v161)
														v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
														v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														v167 = int32(0)
														v169, v169__h = 0x0, 0x0
														v171 = m.G0
														v173 = v171 - int32(496)
														m.G0 = v173
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 32, 8))) = int64(0)
														base.Simd_p_v128_store(m, v173, int32(16), v169, v169__h)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 40, 4))) = v167
														base.Simd_p_v128_store(m, v173, v167, v169, v169__h)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 32, 4))) = int32(3)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 28, 4))) = v173 + int32(48)
														if v165 == v167 {
															v245 = int32(-173)
														} else {
															if base.Ui32(v166-int32(5)) < base.Ui32(int32(-6)) {
																v245 = int32(-170)
															} else {
																if base.Ui32(v166) < base.Ui32(int32(6)) {
																	v204 = v166*int32(52) + int32(18535264)
																} else {
																	v204 = int32(0)
																}
																v206 = F_wc_ecc_curve_load(m, v204, v173, int32(7))
																mBase = m.M
																if v206 != 0 {
																	v241 = v206
																} else {
																	v207 = int32(-173)
																	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 8, 4)))
																	if v208 == int32(0) {
																		v241 = v207
																	} else {
																		v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 12, 4)))
																		if v211 == int32(0) {
																			v241 = v207
																		} else {
																			v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 4, 4)))
																			if v214 == int32(0) {
																				v241 = v207
																			} else {
																				v217 = int32(-217)
																				v218 = F_sp_cmp(m, v165, v214)
																				mBase = m.M
																				if v218 != int32(-1) {
																					v241 = v217
																				} else {
																					v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4, 1))))
																					if v221 == int32(1) {
																						v241 = v217
																					} else {
																						v226 = F_sp_cmp(m, v165+int32(2060), v214)
																						mBase = m.M
																						if v226 != int32(-1) {
																							v241 = v217
																						} else {
																							v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 2064, 1))))
																							if v229 == int32(1) {
																								v241 = v217
																							} else {
																								v232 = int32(-170)
																								v233 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4120, 2))))
																								if v233 != int32(1) {
																									v241 = v232
																								} else {
																									v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4128, 4)))
																									if v236 != int32(1) {
																										v241 = v232
																									} else {
																										v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4124, 1))))
																										if v239 != 0 {
																											v241 = v232
																										} else {
																											v240 = F__ecc_is_point(m, v165, v211, v214)
																											mBase = m.M
																											v241 = v240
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
																F_wc_ecc_curve_free(m, v173)
																mBase = m.M
																v245 = v241
															}
														}
														m.G0 = v173 + int32(496)
														v253 = base.B2i32(v245 == int32(0))
														return v253
													} else {
														v156 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v156)
														return v156
													}
												}
											}
										}
									}
								} else {
									v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									if v106 == int32(0) {
										v161 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v161)
										v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
										v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v167 = int32(0)
										v169, v169__h = 0x0, 0x0
										v171 = m.G0
										v173 = v171 - int32(496)
										m.G0 = v173
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 32, 8))) = int64(0)
										base.Simd_p_v128_store(m, v173, int32(16), v169, v169__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 40, 4))) = v167
										base.Simd_p_v128_store(m, v173, v167, v169, v169__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 32, 4))) = int32(3)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 28, 4))) = v173 + int32(48)
										if v165 == v167 {
											v245 = int32(-173)
										} else {
											if base.Ui32(v166-int32(5)) < base.Ui32(int32(-6)) {
												v245 = int32(-170)
											} else {
												if base.Ui32(v166) < base.Ui32(int32(6)) {
													v204 = v166*int32(52) + int32(18535264)
												} else {
													v204 = int32(0)
												}
												v206 = F_wc_ecc_curve_load(m, v204, v173, int32(7))
												mBase = m.M
												if v206 != 0 {
													v241 = v206
												} else {
													v207 = int32(-173)
													v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 8, 4)))
													if v208 == int32(0) {
														v241 = v207
													} else {
														v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 12, 4)))
														if v211 == int32(0) {
															v241 = v207
														} else {
															v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 4, 4)))
															if v214 == int32(0) {
																v241 = v207
															} else {
																v217 = int32(-217)
																v218 = F_sp_cmp(m, v165, v214)
																mBase = m.M
																if v218 != int32(-1) {
																	v241 = v217
																} else {
																	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4, 1))))
																	if v221 == int32(1) {
																		v241 = v217
																	} else {
																		v226 = F_sp_cmp(m, v165+int32(2060), v214)
																		mBase = m.M
																		if v226 != int32(-1) {
																			v241 = v217
																		} else {
																			v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 2064, 1))))
																			if v229 == int32(1) {
																				v241 = v217
																			} else {
																				v232 = int32(-170)
																				v233 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4120, 2))))
																				if v233 != int32(1) {
																					v241 = v232
																				} else {
																					v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4128, 4)))
																					if v236 != int32(1) {
																						v241 = v232
																					} else {
																						v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4124, 1))))
																						if v239 != 0 {
																							v241 = v232
																						} else {
																							v240 = F__ecc_is_point(m, v165, v211, v214)
																							mBase = m.M
																							v241 = v240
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
												F_wc_ecc_curve_free(m, v173)
												mBase = m.M
												v245 = v241
											}
										}
										m.G0 = v173 + int32(496)
										v253 = base.B2i32(v245 == int32(0))
										return v253
									} else {
										v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 4)))
										if v109 == int32(0) {
											v156 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v156)
											return v156
										} else {
											v113 = v13 + int32(4120)
											v114 = int32(0)
											v123 = base.B2i32(v109 == v114) | base.B2i32(v113 == v114)
											if v123 != 0 {
												v124 = int32(-98)
											} else {
												v124 = v114
											}
											v126 = base.B2i32(v109 == v113)
											if v109 == v113 {
												v127 = v124
											} else {
												v127 = int32(-98)
											}
											if v109 == v113 {
												v151 = v127
											} else {
												if v123 != 0 {
													v151 = v127
												} else {
													v129 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 2))))
													v130 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 2, 2))))
													if base.Ui32(v130) < base.Ui32(v129) {
														v151 = int32(-98)
													} else {
														if v129 == int32(0) {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 8, 4))) = int32(0)
														} else {
															v137 = v129 << (uint(int32(2)) % 32)
															if v137 == int32(0) {
															} else {
																base.MemoryCopy(m, v13+int32(4128), v109+int32(8), v137)
															}
														}
														v146 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 2))))
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 2))) = uint16(v146)
														v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4, 1))) = uint8(v148)
														v151 = int32(0)
													}
												}
											}
											if v151 == int32(0) {
												v161 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v161)
												v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
												v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v167 = int32(0)
												v169, v169__h = 0x0, 0x0
												v171 = m.G0
												v173 = v171 - int32(496)
												m.G0 = v173
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 32, 8))) = int64(0)
												base.Simd_p_v128_store(m, v173, int32(16), v169, v169__h)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 40, 4))) = v167
												base.Simd_p_v128_store(m, v173, v167, v169, v169__h)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 32, 4))) = int32(3)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 28, 4))) = v173 + int32(48)
												if v165 == v167 {
													v245 = int32(-173)
												} else {
													if base.Ui32(v166-int32(5)) < base.Ui32(int32(-6)) {
														v245 = int32(-170)
													} else {
														if base.Ui32(v166) < base.Ui32(int32(6)) {
															v204 = v166*int32(52) + int32(18535264)
														} else {
															v204 = int32(0)
														}
														v206 = F_wc_ecc_curve_load(m, v204, v173, int32(7))
														mBase = m.M
														if v206 != 0 {
															v241 = v206
														} else {
															v207 = int32(-173)
															v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 8, 4)))
															if v208 == int32(0) {
																v241 = v207
															} else {
																v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 12, 4)))
																if v211 == int32(0) {
																	v241 = v207
																} else {
																	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 4, 4)))
																	if v214 == int32(0) {
																		v241 = v207
																	} else {
																		v217 = int32(-217)
																		v218 = F_sp_cmp(m, v165, v214)
																		mBase = m.M
																		if v218 != int32(-1) {
																			v241 = v217
																		} else {
																			v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4, 1))))
																			if v221 == int32(1) {
																				v241 = v217
																			} else {
																				v226 = F_sp_cmp(m, v165+int32(2060), v214)
																				mBase = m.M
																				if v226 != int32(-1) {
																					v241 = v217
																				} else {
																					v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 2064, 1))))
																					if v229 == int32(1) {
																						v241 = v217
																					} else {
																						v232 = int32(-170)
																						v233 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4120, 2))))
																						if v233 != int32(1) {
																							v241 = v232
																						} else {
																							v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4128, 4)))
																							if v236 != int32(1) {
																								v241 = v232
																							} else {
																								v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4124, 1))))
																								if v239 != 0 {
																									v241 = v232
																								} else {
																									v240 = F__ecc_is_point(m, v165, v211, v214)
																									mBase = m.M
																									v241 = v240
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
														F_wc_ecc_curve_free(m, v173)
														mBase = m.M
														v245 = v241
													}
												}
												m.G0 = v173 + int32(496)
												v253 = base.B2i32(v245 == int32(0))
												return v253
											} else {
												v156 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v156)
												return v156
											}
										}
									}
								}
							}
						}
					} else {
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						if v60 != 0 {
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
							if v61 == int32(0) {
								v156 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v156)
								return v156
							} else {
								v65 = v13 + int32(2060)
								v66 = int32(0)
								v75 = base.B2i32(v61 == v66) | base.B2i32(v65 == v66)
								if v75 != 0 {
									v76 = int32(-98)
								} else {
									v76 = v66
								}
								v78 = base.B2i32(v61 == v65)
								if v61 == v65 {
									v79 = v76
								} else {
									v79 = int32(-98)
								}
								if v61 == v65 {
									v103 = v79
								} else {
									if v75 != 0 {
										v103 = v79
									} else {
										v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 2))))
										v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 2, 2))))
										if base.Ui32(v82) < base.Ui32(v81) {
											v103 = int32(-98)
										} else {
											if v81 == int32(0) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4))) = int32(0)
											} else {
												v89 = v81 << (uint(int32(2)) % 32)
												if v89 == int32(0) {
												} else {
													base.MemoryCopy(m, v13+int32(2068), v61+int32(8), v89)
												}
											}
											v98 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 2))))
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 2))) = uint16(v98)
											v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 1))) = uint8(v100)
											v103 = int32(0)
										}
									}
								}
								if v103 != 0 {
									v156 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v156)
									return v156
								} else {
									v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									if v106 == int32(0) {
										v161 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v161)
										v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
										v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v167 = int32(0)
										v169, v169__h = 0x0, 0x0
										v171 = m.G0
										v173 = v171 - int32(496)
										m.G0 = v173
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 32, 8))) = int64(0)
										base.Simd_p_v128_store(m, v173, int32(16), v169, v169__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 40, 4))) = v167
										base.Simd_p_v128_store(m, v173, v167, v169, v169__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 32, 4))) = int32(3)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 28, 4))) = v173 + int32(48)
										if v165 == v167 {
											v245 = int32(-173)
										} else {
											if base.Ui32(v166-int32(5)) < base.Ui32(int32(-6)) {
												v245 = int32(-170)
											} else {
												if base.Ui32(v166) < base.Ui32(int32(6)) {
													v204 = v166*int32(52) + int32(18535264)
												} else {
													v204 = int32(0)
												}
												v206 = F_wc_ecc_curve_load(m, v204, v173, int32(7))
												mBase = m.M
												if v206 != 0 {
													v241 = v206
												} else {
													v207 = int32(-173)
													v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 8, 4)))
													if v208 == int32(0) {
														v241 = v207
													} else {
														v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 12, 4)))
														if v211 == int32(0) {
															v241 = v207
														} else {
															v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 4, 4)))
															if v214 == int32(0) {
																v241 = v207
															} else {
																v217 = int32(-217)
																v218 = F_sp_cmp(m, v165, v214)
																mBase = m.M
																if v218 != int32(-1) {
																	v241 = v217
																} else {
																	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4, 1))))
																	if v221 == int32(1) {
																		v241 = v217
																	} else {
																		v226 = F_sp_cmp(m, v165+int32(2060), v214)
																		mBase = m.M
																		if v226 != int32(-1) {
																			v241 = v217
																		} else {
																			v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 2064, 1))))
																			if v229 == int32(1) {
																				v241 = v217
																			} else {
																				v232 = int32(-170)
																				v233 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4120, 2))))
																				if v233 != int32(1) {
																					v241 = v232
																				} else {
																					v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4128, 4)))
																					if v236 != int32(1) {
																						v241 = v232
																					} else {
																						v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4124, 1))))
																						if v239 != 0 {
																							v241 = v232
																						} else {
																							v240 = F__ecc_is_point(m, v165, v211, v214)
																							mBase = m.M
																							v241 = v240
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
												F_wc_ecc_curve_free(m, v173)
												mBase = m.M
												v245 = v241
											}
										}
										m.G0 = v173 + int32(496)
										v253 = base.B2i32(v245 == int32(0))
										return v253
									} else {
										v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 4)))
										if v109 == int32(0) {
											v156 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v156)
											return v156
										} else {
											v113 = v13 + int32(4120)
											v114 = int32(0)
											v123 = base.B2i32(v109 == v114) | base.B2i32(v113 == v114)
											if v123 != 0 {
												v124 = int32(-98)
											} else {
												v124 = v114
											}
											v126 = base.B2i32(v109 == v113)
											if v109 == v113 {
												v127 = v124
											} else {
												v127 = int32(-98)
											}
											if v109 == v113 {
												v151 = v127
											} else {
												if v123 != 0 {
													v151 = v127
												} else {
													v129 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 2))))
													v130 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 2, 2))))
													if base.Ui32(v130) < base.Ui32(v129) {
														v151 = int32(-98)
													} else {
														if v129 == int32(0) {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 8, 4))) = int32(0)
														} else {
															v137 = v129 << (uint(int32(2)) % 32)
															if v137 == int32(0) {
															} else {
																base.MemoryCopy(m, v13+int32(4128), v109+int32(8), v137)
															}
														}
														v146 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 2))))
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 2))) = uint16(v146)
														v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4, 1))) = uint8(v148)
														v151 = int32(0)
													}
												}
											}
											if v151 == int32(0) {
												v161 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v161)
												v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
												v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v167 = int32(0)
												v169, v169__h = 0x0, 0x0
												v171 = m.G0
												v173 = v171 - int32(496)
												m.G0 = v173
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 32, 8))) = int64(0)
												base.Simd_p_v128_store(m, v173, int32(16), v169, v169__h)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 40, 4))) = v167
												base.Simd_p_v128_store(m, v173, v167, v169, v169__h)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 32, 4))) = int32(3)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 28, 4))) = v173 + int32(48)
												if v165 == v167 {
													v245 = int32(-173)
												} else {
													if base.Ui32(v166-int32(5)) < base.Ui32(int32(-6)) {
														v245 = int32(-170)
													} else {
														if base.Ui32(v166) < base.Ui32(int32(6)) {
															v204 = v166*int32(52) + int32(18535264)
														} else {
															v204 = int32(0)
														}
														v206 = F_wc_ecc_curve_load(m, v204, v173, int32(7))
														mBase = m.M
														if v206 != 0 {
															v241 = v206
														} else {
															v207 = int32(-173)
															v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 8, 4)))
															if v208 == int32(0) {
																v241 = v207
															} else {
																v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 12, 4)))
																if v211 == int32(0) {
																	v241 = v207
																} else {
																	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 4, 4)))
																	if v214 == int32(0) {
																		v241 = v207
																	} else {
																		v217 = int32(-217)
																		v218 = F_sp_cmp(m, v165, v214)
																		mBase = m.M
																		if v218 != int32(-1) {
																			v241 = v217
																		} else {
																			v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4, 1))))
																			if v221 == int32(1) {
																				v241 = v217
																			} else {
																				v226 = F_sp_cmp(m, v165+int32(2060), v214)
																				mBase = m.M
																				if v226 != int32(-1) {
																					v241 = v217
																				} else {
																					v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 2064, 1))))
																					if v229 == int32(1) {
																						v241 = v217
																					} else {
																						v232 = int32(-170)
																						v233 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4120, 2))))
																						if v233 != int32(1) {
																							v241 = v232
																						} else {
																							v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4128, 4)))
																							if v236 != int32(1) {
																								v241 = v232
																							} else {
																								v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4124, 1))))
																								if v239 != 0 {
																									v241 = v232
																								} else {
																									v240 = F__ecc_is_point(m, v165, v211, v214)
																									mBase = m.M
																									v241 = v240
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
														F_wc_ecc_curve_free(m, v173)
														mBase = m.M
														v245 = v241
													}
												}
												m.G0 = v173 + int32(496)
												v253 = base.B2i32(v245 == int32(0))
												return v253
											} else {
												v156 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v156)
												return v156
											}
										}
									}
								}
							}
						} else {
							v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							if v106 == int32(0) {
								v161 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v161)
								v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
								v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v167 = int32(0)
								v169, v169__h = 0x0, 0x0
								v171 = m.G0
								v173 = v171 - int32(496)
								m.G0 = v173
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 32, 8))) = int64(0)
								base.Simd_p_v128_store(m, v173, int32(16), v169, v169__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 40, 4))) = v167
								base.Simd_p_v128_store(m, v173, v167, v169, v169__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 32, 4))) = int32(3)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 28, 4))) = v173 + int32(48)
								if v165 == v167 {
									v245 = int32(-173)
								} else {
									if base.Ui32(v166-int32(5)) < base.Ui32(int32(-6)) {
										v245 = int32(-170)
									} else {
										if base.Ui32(v166) < base.Ui32(int32(6)) {
											v204 = v166*int32(52) + int32(18535264)
										} else {
											v204 = int32(0)
										}
										v206 = F_wc_ecc_curve_load(m, v204, v173, int32(7))
										mBase = m.M
										if v206 != 0 {
											v241 = v206
										} else {
											v207 = int32(-173)
											v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 8, 4)))
											if v208 == int32(0) {
												v241 = v207
											} else {
												v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 12, 4)))
												if v211 == int32(0) {
													v241 = v207
												} else {
													v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 4, 4)))
													if v214 == int32(0) {
														v241 = v207
													} else {
														v217 = int32(-217)
														v218 = F_sp_cmp(m, v165, v214)
														mBase = m.M
														if v218 != int32(-1) {
															v241 = v217
														} else {
															v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4, 1))))
															if v221 == int32(1) {
																v241 = v217
															} else {
																v226 = F_sp_cmp(m, v165+int32(2060), v214)
																mBase = m.M
																if v226 != int32(-1) {
																	v241 = v217
																} else {
																	v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 2064, 1))))
																	if v229 == int32(1) {
																		v241 = v217
																	} else {
																		v232 = int32(-170)
																		v233 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4120, 2))))
																		if v233 != int32(1) {
																			v241 = v232
																		} else {
																			v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4128, 4)))
																			if v236 != int32(1) {
																				v241 = v232
																			} else {
																				v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4124, 1))))
																				if v239 != 0 {
																					v241 = v232
																				} else {
																					v240 = F__ecc_is_point(m, v165, v211, v214)
																					mBase = m.M
																					v241 = v240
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
										F_wc_ecc_curve_free(m, v173)
										mBase = m.M
										v245 = v241
									}
								}
								m.G0 = v173 + int32(496)
								v253 = base.B2i32(v245 == int32(0))
								return v253
							} else {
								v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 4)))
								if v109 == int32(0) {
									v156 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v156)
									return v156
								} else {
									v113 = v13 + int32(4120)
									v114 = int32(0)
									v123 = base.B2i32(v109 == v114) | base.B2i32(v113 == v114)
									if v123 != 0 {
										v124 = int32(-98)
									} else {
										v124 = v114
									}
									v126 = base.B2i32(v109 == v113)
									if v109 == v113 {
										v127 = v124
									} else {
										v127 = int32(-98)
									}
									if v109 == v113 {
										v151 = v127
									} else {
										if v123 != 0 {
											v151 = v127
										} else {
											v129 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 2))))
											v130 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 2, 2))))
											if base.Ui32(v130) < base.Ui32(v129) {
												v151 = int32(-98)
											} else {
												if v129 == int32(0) {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 8, 4))) = int32(0)
												} else {
													v137 = v129 << (uint(int32(2)) % 32)
													if v137 == int32(0) {
													} else {
														base.MemoryCopy(m, v13+int32(4128), v109+int32(8), v137)
													}
												}
												v146 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 2))))
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 2))) = uint16(v146)
												v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4, 1))) = uint8(v148)
												v151 = int32(0)
											}
										}
									}
									if v151 == int32(0) {
										v161 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v161)
										v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
										v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v167 = int32(0)
										v169, v169__h = 0x0, 0x0
										v171 = m.G0
										v173 = v171 - int32(496)
										m.G0 = v173
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 32, 8))) = int64(0)
										base.Simd_p_v128_store(m, v173, int32(16), v169, v169__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 40, 4))) = v167
										base.Simd_p_v128_store(m, v173, v167, v169, v169__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 32, 4))) = int32(3)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 28, 4))) = v173 + int32(48)
										if v165 == v167 {
											v245 = int32(-173)
										} else {
											if base.Ui32(v166-int32(5)) < base.Ui32(int32(-6)) {
												v245 = int32(-170)
											} else {
												if base.Ui32(v166) < base.Ui32(int32(6)) {
													v204 = v166*int32(52) + int32(18535264)
												} else {
													v204 = int32(0)
												}
												v206 = F_wc_ecc_curve_load(m, v204, v173, int32(7))
												mBase = m.M
												if v206 != 0 {
													v241 = v206
												} else {
													v207 = int32(-173)
													v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 8, 4)))
													if v208 == int32(0) {
														v241 = v207
													} else {
														v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 12, 4)))
														if v211 == int32(0) {
															v241 = v207
														} else {
															v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 4, 4)))
															if v214 == int32(0) {
																v241 = v207
															} else {
																v217 = int32(-217)
																v218 = F_sp_cmp(m, v165, v214)
																mBase = m.M
																if v218 != int32(-1) {
																	v241 = v217
																} else {
																	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4, 1))))
																	if v221 == int32(1) {
																		v241 = v217
																	} else {
																		v226 = F_sp_cmp(m, v165+int32(2060), v214)
																		mBase = m.M
																		if v226 != int32(-1) {
																			v241 = v217
																		} else {
																			v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 2064, 1))))
																			if v229 == int32(1) {
																				v241 = v217
																			} else {
																				v232 = int32(-170)
																				v233 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4120, 2))))
																				if v233 != int32(1) {
																					v241 = v232
																				} else {
																					v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4128, 4)))
																					if v236 != int32(1) {
																						v241 = v232
																					} else {
																						v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4124, 1))))
																						if v239 != 0 {
																							v241 = v232
																						} else {
																							v240 = F__ecc_is_point(m, v165, v211, v214)
																							mBase = m.M
																							v241 = v240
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
												F_wc_ecc_curve_free(m, v173)
												mBase = m.M
												v245 = v241
											}
										}
										m.G0 = v173 + int32(496)
										v253 = base.B2i32(v245 == int32(0))
										return v253
									} else {
										v156 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v156)
										return v156
									}
								}
							}
						}
					}
				}
			} else {
				v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v167 = int32(0)
				v169, v169__h = 0x0, 0x0
				v171 = m.G0
				v173 = v171 - int32(496)
				m.G0 = v173
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 32, 8))) = int64(0)
				base.Simd_p_v128_store(m, v173, int32(16), v169, v169__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 40, 4))) = v167
				base.Simd_p_v128_store(m, v173, v167, v169, v169__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 32, 4))) = int32(3)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 28, 4))) = v173 + int32(48)
				if v165 == v167 {
					v245 = int32(-173)
				} else {
					if base.Ui32(v166-int32(5)) < base.Ui32(int32(-6)) {
						v245 = int32(-170)
					} else {
						if base.Ui32(v166) < base.Ui32(int32(6)) {
							v204 = v166*int32(52) + int32(18535264)
						} else {
							v204 = int32(0)
						}
						v206 = F_wc_ecc_curve_load(m, v204, v173, int32(7))
						mBase = m.M
						if v206 != 0 {
							v241 = v206
						} else {
							v207 = int32(-173)
							v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 8, 4)))
							if v208 == int32(0) {
								v241 = v207
							} else {
								v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 12, 4)))
								if v211 == int32(0) {
									v241 = v207
								} else {
									v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 4, 4)))
									if v214 == int32(0) {
										v241 = v207
									} else {
										v217 = int32(-217)
										v218 = F_sp_cmp(m, v165, v214)
										mBase = m.M
										if v218 != int32(-1) {
											v241 = v217
										} else {
											v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4, 1))))
											if v221 == int32(1) {
												v241 = v217
											} else {
												v226 = F_sp_cmp(m, v165+int32(2060), v214)
												mBase = m.M
												if v226 != int32(-1) {
													v241 = v217
												} else {
													v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 2064, 1))))
													if v229 == int32(1) {
														v241 = v217
													} else {
														v232 = int32(-170)
														v233 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4120, 2))))
														if v233 != int32(1) {
															v241 = v232
														} else {
															v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4128, 4)))
															if v236 != int32(1) {
																v241 = v232
															} else {
																v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4124, 1))))
																if v239 != 0 {
																	v241 = v232
																} else {
																	v240 = F__ecc_is_point(m, v165, v211, v214)
																	mBase = m.M
																	v241 = v240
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
						F_wc_ecc_curve_free(m, v173)
						mBase = m.M
						v245 = v241
					}
				}
				m.G0 = v173 + int32(496)
				v253 = base.B2i32(v245 == int32(0))
				return v253
			}
		}
	}
}
func F_wolfssl_ec_group_d2i(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v40, v40__h uint64
	_, _ = v40, v40__h
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v158 int32
	_ = v158
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v4
	if l1 == v4 {
		v189 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v9 + int32(16)
	return v189
L2:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v17 == int32(0) {
		v189 = v4
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l0 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v22 = v20
	goto L6
L5:
	;
	v22 = int32(0)
	goto L6
L6:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	if v23 != int32(6) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	if v22 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L8:
	;
	v31 = int32(0)
	v32 = m.G0
	v34 = v32 - int32(32)
	m.G0 = v34
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 24, 4))) = v31
	v40, v40__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v34, v31, v40, v40__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4))) = int32(3)
	v47 = F_GetASN_Items(m, int32(15938354), v34, int32(1), v31, v17, v9+int32(12), l2)
	mBase = m.M
	if v47 == v31 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if v47 != 0 {
		goto L7
	} else {
		goto L13
	}
L10:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(8))), 0, 4))) = v50
	goto L12
L11:
	;
	goto L12
L12:
	;
	m.G0 = v34 + int32(32)
	goto L9
L13:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	if v55 <= int32(2131000839) {
		goto L19
	} else {
		goto L20
	}
L14:
	;
	if v85 < int32(0) {
		goto L7
	} else {
		goto L35
	}
L15:
	;
	goto L30
L16:
	;
	v78 = int32(18535420)
	goto L15
L17:
	;
	v78 = int32(18535472)
	goto L15
L18:
	;
	v85 = int32(-174)
	goto L14
L19:
	;
	if v55 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L21
L21:
	;
	switch v55 - int32(2131000840) {
	case 0:
		goto L17
	case 1:
		goto L16
	case 2:
		v78 = int32(18535264)
		goto L15
	default:
		goto L18
	}
L22:
	;
	v85 = int32(-173)
	goto L14
L23:
	;
	goto L24
L24:
	;
	if v55 != int32(1229554967) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	if v55 != int32(1246332183) {
		goto L18
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v78 = int32(18535368)
	goto L15
L28:
	;
	v78 = int32(18535316)
	goto L15
L30:
	;
	goto L31
L31:
	;
	goto L33
L33:
	;
	goto L34
L34:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4)))
	v85 = v83
	goto L14
L35:
	;
	v90 = v85 - int32(1)
	if base.Ui32(v90) <= base.Ui32(int32(26)) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90<<(uint(int32(1))%32)+int32(15928232))), 0, 2))))
	v98 = v97
	goto L38
L37:
	;
	v98 = int32(-1)
	goto L38
L38:
	;
	if v22 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v174 + v175
	v189 = v173
	goto L1
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v171
	v173 = v171
	goto L39
L41:
	;
	v102 = F_wolfSSL_EC_GROUP_new_by_curve_name(m, v98)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	goto L43
L43:
	;
	v112 = v98 - int32(1)
	if base.Ui32(v112) <= base.Ui32(int32(26)) {
		goto L54
	} else {
		goto L55
	}
L44:
	;
	return int32(0)
L45:
	;
	if v102 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v106 = l0
	goto L48
L47:
	;
	v106 = int32(0)
	goto L48
L48:
	;
	if v106 != 0 {
		v171 = v102
		goto L40
	} else {
		goto L49
	}
L49:
	;
	if v102 != 0 {
		v173 = v102
		goto L39
	} else {
		goto L50
	}
L50:
	;
	v189 = int32(0)
	goto L1
L51:
	;
	if l0 == int32(0) {
		v173 = v22
		goto L39
	} else {
		goto L65
	}
L52:
	;
	goto L51
L53:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18535264, 0, 4)))
	if v131 == int32(0) {
		goto L52
	} else {
		goto L58
	}
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(-1)
	v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112<<(uint(int32(1))%32)+int32(15928232))), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4))) = v121
	v129 = v98
	goto L53
L55:
	;
	goto L56
L56:
	;
	v123 = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v123
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4))) = v98
	v126 = F_NIDToEccEnum(m, v98)
	mBase = m.M
	if v126 == v123 {
		goto L52
	} else {
		goto L57
	}
L57:
	;
	v129 = v126
	goto L53
L58:
	;
	v137 = int32(44)
	v138 = int32(0)
	goto L59
L59:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+int32(18535224))), 0, 4)))
	if v129 == v143 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	goto L52
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v138
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+int32(18535264))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v148
	goto L51
L62:
	;
	goto L63
L63:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+int32(18535272))), 0, 4)))
	if v158 != 0 {
		v137 = v137 + int32(52)
		v138 = v138 + int32(1)
		goto L59
	} else {
		goto L64
	}
L64:
	;
	goto L60
L65:
	;
	v171 = v22
	goto L40
L66:
	;
	v189 = int32(0)
	goto L1
L67:
	;
	goto L68
L68:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v182 == v22 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v189 = int32(0)
	goto L1
L70:
	;
	goto L71
L71:
	;
	F_wolfSSL_Free(m, v22)
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L44
	} else {
		goto L72
	}
L72:
	;
	v189 = int32(0)
	goto L1
}
