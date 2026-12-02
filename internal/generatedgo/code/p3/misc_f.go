package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_FreeAltNames(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v4 = l0
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 16, 4)))
	if v8 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 12, 4)))
	if v9 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	F_wolfSSL_Free(m, v4)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L12
	} else {
		goto L14
	}
L9:
	;
	F_wolfSSL_Free(m, v9)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 16, 4))) = int32(0)
	goto L8
L12:
	;
	return
L13:
	;
	goto L11
L14:
	;
	if v7 != 0 {
		v4 = v7
		goto L4
	} else {
		goto L15
	}
L15:
	;
	goto L5
}
func F_FreeSignerTableType(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v17 int32
	_ = v17
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	v5 = int32(0)
	if v5 < l1 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v17 = v5
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v30 = l0 + v17<<(uint(int32(2))%32)
	goto L6
L5:
	;
	goto L3
L6:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	if v33 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v99 = v17 + int32(1)
	if v99 != l1 {
		v17 = v99
		goto L4
	} else {
		goto L46
	}
L8:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 116, 1))))
	if l2 != v34 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	goto L7
L11:
	;
	v30 = v33 + int32(120)
	goto L6
L12:
	;
	goto L13
L13:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 120, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v38
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 24, 4)))
	if v40 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	F_wolfSSL_Free(m, v40)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 4)))
	if v43 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	return
L18:
	;
	goto L16
L19:
	;
	F_wolfSSL_Free(m, v43)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L17
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 28, 4)))
	if v46 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	goto L21
L23:
	;
	v50 = v46
	goto L26
L24:
	;
	goto L25
L25:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 32, 4)))
	if v71 != 0 {
		goto L34
	} else {
		goto L35
	}
L26:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
	if v57 != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	goto L25
L28:
	;
	F_wolfSSL_Free(m, v57)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L17
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	F_wolfSSL_Free(m, v50)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L17
	} else {
		goto L32
	}
L31:
	;
	goto L30
L32:
	;
	if v56 != 0 {
		v50 = v56
		goto L26
	} else {
		goto L33
	}
L33:
	;
	goto L27
L34:
	;
	v75 = v71
	goto L37
L35:
	;
	goto L36
L36:
	;
	F_wolfSSL_Free(m, v33)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L17
	} else {
		goto L45
	}
L37:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4)))
	if v82 != 0 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	goto L36
L39:
	;
	F_wolfSSL_Free(m, v82)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L17
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	F_wolfSSL_Free(m, v75)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L17
	} else {
		goto L43
	}
L42:
	;
	goto L41
L43:
	;
	if v81 != 0 {
		v75 = v81
		goto L37
	} else {
		goto L44
	}
L44:
	;
	goto L38
L45:
	;
	goto L6
L46:
	;
	goto L5
}
func F_fcntl(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int64
	_ = v42
	var v44 int64
	_ = v44
	var v45 int32
	_ = v45
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	switch l1 - int32(1) {
	case 0:
		v17 = m.Wasix_32v1.Fd_fdflags_get(m, l0, v10+int32(8))
		mBase = m.M
		v19 = v17 & int32(65535)
		if v19 != 0 {
			v20 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v19
			v93 = int32(-1)
		} else {
			v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 2))))
			v93 = v23 & int32(1)
		}
	case 1:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = l2 + int32(4)
		v29 = F___wasi_fd_fdflags_set(m, l0)
		mBase = m.M
		if v29 == int32(0) {
			v93 = int32(0)
		} else {
			v33 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v29
			v93 = int32(-1)
		}
	case 2:
		v38 = F___wasi_fd_fdstat_get(m, l0, v10+int32(8))
		mBase = m.M
		if v38 != 0 {
			v39 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))) = v38
			v93 = int32(-1)
		} else {
			v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8)))
			v44 = v42 & int64(64)
			v45 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 10, 2))))
			if v42&int64(16386) != int64(0) {
				if v44 != int64(0) {
					v93 = v45 | int32(335544320)
				} else {
					v93 = v45 | int32(67108864)
				}
			} else {
				if v44 != int64(0) {
					v93 = v45 | int32(268435456)
				} else {
					v93 = v45 | int32(134217728)
				}
			}
		}
	case 3:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = l2 + int32(4)
		v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v68 = F___wasi_fd_fdstat_set_flags(m, l0, v65&int32(4095))
		mBase = m.M
		if v68 == int32(0) {
			v93 = int32(0)
		} else {
			v72 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = v68
			v93 = int32(-1)
		}
	case 4, 5:
		v75 = int32(4)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = l2 + v75
		v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v83 = m.Wasix_32v1.Fd_dup2(m, l0, v78, base.B2i32(l1 == int32(6)), v10+v75)
		mBase = m.M
		v85 = v83 & int32(65535)
		if v85 != 0 {
			v86 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4))) = v85
			v93 = int32(-1)
		} else {
			v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
			v93 = v89
		}
	default:
		v90 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = int32(28)
		v93 = int32(-1)
	}
	m.G0 = v10 + int32(32)
	return v93
}
func F_feof(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v4 < int32(0) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v84 = v7
	} else {
		v12 = m.G1
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(4))), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
		if v16 == v17&int32(-1073741825) {
			v66 = int32(0)
		} else {
			v24 = l0 + int32(72)
			v25 = int32(0)
			v27 = base.AtomicRmwCmpxchg32(m, v24, v25, v25, v16)
			if v27 == v25 {
			} else {
				v30 = int32(0)
				v32 = v16 | int32(1073741824)
				v34 = base.AtomicRmwCmpxchg32(m, v24, v30, v30, v32)
				if v34 == v30 {
				} else {
					v37 = v34
					for {
						if v37&int32(1073741824) != 0 {
							v49 = v37
							F___wait(m, v24, int32(0), v49)
							mBase = m.M
						} else {
							v45 = v37 | int32(1073741824)
							v47 = base.AtomicRmwCmpxchg32(m, v24, int32(0), v37, v45)
							if v47 != v37 {
							} else {
								v49 = v45
								F___wait(m, v24, int32(0), v49)
								mBase = m.M
							}
						}
						v53 = int32(0)
						v55 = base.AtomicRmwCmpxchg32(m, v24, v53, v53, v32)
						if v55 != 0 {
							v37 = v55
							continue
						} else {
							break
						}
						break
					}
				}
			}
			v66 = int32(1)
		}
		v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v66 == int32(0) {
			v84 = v67
		} else {
			v72 = l0 + int32(72)
			for {
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
				v76 = int32(0)
				v78 = base.AtomicRmwCmpxchg32(m, v72, v76, v75, v76)
				if v75 != v78 {
					continue
				} else {
					break
				}
				break
			}
			if v75&int32(1073741824) != 0 {
				F___wasilibc_futex_wake_wasix(m, v72, int32(1))
				mBase = m.M
			} else {
			}
			v84 = v67
		}
	}
	return int32(base.Ui32(v84)>>(uint(int32(4))%32)) & int32(1)
}
func F_fileno(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v4 < int32(0) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
		v84 = v7
	} else {
		v12 = m.G1
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(4))), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
		if v16 == v17&int32(-1073741825) {
			v66 = int32(0)
		} else {
			v24 = l0 + int32(72)
			v25 = int32(0)
			v27 = base.AtomicRmwCmpxchg32(m, v24, v25, v25, v16)
			if v27 == v25 {
			} else {
				v30 = int32(0)
				v32 = v16 | int32(1073741824)
				v34 = base.AtomicRmwCmpxchg32(m, v24, v30, v30, v32)
				if v34 == v30 {
				} else {
					v37 = v34
					for {
						if v37&int32(1073741824) != 0 {
							v49 = v37
							F___wait(m, v24, int32(0), v49)
							mBase = m.M
						} else {
							v45 = v37 | int32(1073741824)
							v47 = base.AtomicRmwCmpxchg32(m, v24, int32(0), v37, v45)
							if v47 != v37 {
							} else {
								v49 = v45
								F___wait(m, v24, int32(0), v49)
								mBase = m.M
							}
						}
						v53 = int32(0)
						v55 = base.AtomicRmwCmpxchg32(m, v24, v53, v53, v32)
						if v55 != 0 {
							v37 = v55
							continue
						} else {
							break
						}
						break
					}
				}
			}
			v66 = int32(1)
		}
		v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
		if v66 == int32(0) {
			v84 = v67
		} else {
			v72 = l0 + int32(72)
			for {
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
				v76 = int32(0)
				v78 = base.AtomicRmwCmpxchg32(m, v72, v76, v75, v76)
				if v75 != v78 {
					continue
				} else {
					break
				}
				break
			}
			if v75&int32(1073741824) != 0 {
				F___wasilibc_futex_wake_wasix(m, v72, int32(1))
				mBase = m.M
			} else {
			}
			v84 = v67
		}
	}
	if v84 < int32(0) {
		v88 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = int32(8)
		v92 = int32(-1)
	} else {
		v92 = v84
	}
	return v92
}
func F_fmt_usec(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	switch l2 - int32(1) {
	case 0:
		v7 = base.I32_rem_u_s(l0, int32(10))
		v9 = v7 | int32(48)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v9)
		return l1 + int32(1)
	case 1:
		v18 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0&int32(255)<<(uint(int32(1))%32))), 16017632, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v18)
		return l1 + int32(2)
	case 2:
		v23 = int32(100)
		v24 = base.I32_div_u_s(l0, v23)
		v26 = base.I32_rem_u_s(v24, int32(10))
		v28 = v26 | int32(48)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v28)
		v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((l0-v24*v23)<<(uint(int32(1))%32))), 16017632, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 2))) = uint16(v35)
		return l1 + int32(3)
	case 3:
		v40 = int32(65535)
		v42 = int32(100)
		v43 = base.I32_div_u_s(l0&v40, v42)
		v46 = int32(1)
		v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43&int32(255)<<(uint(v46)%32))), 16017632, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v48)
		v57 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((l0-v43*v42)&v40<<(uint(v46)%32))), 16017632, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))) = uint16(v57)
		return l1 + int32(4)
	case 4:
		v62 = int32(10000)
		v63 = base.I32_div_u_s(l0, v62)
		v65 = base.I32_rem_u_s(v63, int32(10))
		v67 = v65 | int32(48)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v67)
		v70 = base.I32_rem_u_s(l0, v62)
		v71 = int32(100)
		v72 = base.I32_div_u_s(v70, v71)
		v73 = int32(1)
		v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72<<(uint(v73)%32))), 16017632, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 2))) = uint16(v75)
		v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v70-v72*v71)&int32(65535)<<(uint(v73)%32))), 16017632, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 2))) = uint16(v84)
		return l1 + int32(5)
	case 5:
		v89 = int32(10000)
		v90 = base.I32_div_u_s(l0, v89)
		v93 = int32(1)
		v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90&int32(255)<<(uint(v93)%32))), 16017632, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v95)
		v99 = l0 - v90*v89
		v100 = int32(65535)
		v102 = int32(100)
		v103 = base.I32_div_u_s(v99&v100, v102)
		v106 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103<<(uint(v93)%32))), 16017632, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))) = uint16(v106)
		v115 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v99-v103*v102)&v100<<(uint(v93)%32))), 16017632, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))) = uint16(v115)
		v120 = l1 + int32(6)
		return v120
	default:
		v120 = l1
		return v120
	}
}
func F_free_user_var(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v3 == int32(0) {
		return
	} else {
		if v3 == l0+int32(40) {
			return
		} else {
			F_my_free(m, v3)
			mBase = m.M
			v10 = m.ExcPending
			if v10 != 0 {
				return
			} else {
				return
			}
		}
	}
}
func F_freeaddrinfo(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v35 int64
	_ = v35
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	v5 = l0
	v6 = int32(0)
	for {
		v10 = v6 + int32(1)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 28, 4)))
		if v11 != 0 {
			v5 = v11
			v6 = v10
			continue
		} else {
			break
		}
		break
	}
	v12 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 2))))
	v15 = v5 + v12*int32(-80)
	v17 = v15 - int32(-64)
	F___lock(m, v17)
	mBase = m.M
	v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 70, 2))))
	v20 = v19 - v10
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 70, 2))) = uint16(v20)
	if v10&int32(65535) == v19 {
		if v15 == int32(0) {
		} else {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v28 == int32(0) {
			} else {
				v32 = F_malloc_usable_size(m, v15)
				mBase = m.M
				v35 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v32))
			}
		}
		F_dlfree(m, v15)
		mBase = m.M
		return
	} else {
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		if int32(0) <= v38 {
		} else {
			for {
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
				v47 = base.AtomicRmwCmpxchg32(m, v17, int32(0), v43, v43+int32(2147483647))
				if v43 != v47 {
					continue
				} else {
					break
				}
				break
			}
			if v43 == int32(-2147483647) {
			} else {
				F___wasilibc_futex_wake_wasix(m, v17, int32(1))
				mBase = m.M
			}
		}
		return
	}
}
func F_freelocale(m *base.Module, l0 int32) {
	if base.B2i32(l0 != int32(0))&base.B2i32(l0 != int32(8960504))&base.B2i32(l0 != int32(8960528))&base.B2i32(l0 != int32(27462128))&base.B2i32(l0 != int32(27462152)) != 0 {
		F_dlfree(m, l0)
	} else {
	}
	return
}
func F_ftell(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int64
	_ = v85
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v102 int64
	_ = v102
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v121 int32
	_ = v121
	v6 = int32(1)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if int32(0) <= v8 {
		v15 = m.G1
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(4))), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
		if v19 == v20&int32(-1073741825) {
			v69 = int32(0)
		} else {
			v27 = l0 + int32(72)
			v28 = int32(0)
			v30 = base.AtomicRmwCmpxchg32(m, v27, v28, v28, v19)
			if v30 == v28 {
			} else {
				v33 = int32(0)
				v35 = v19 | int32(1073741824)
				v37 = base.AtomicRmwCmpxchg32(m, v27, v33, v33, v35)
				if v37 == v33 {
				} else {
					v40 = v37
					for {
						if v40&int32(1073741824) != 0 {
							v52 = v40
							F___wait(m, v27, int32(0), v52)
							mBase = m.M
						} else {
							v48 = v40 | int32(1073741824)
							v50 = base.AtomicRmwCmpxchg32(m, v27, int32(0), v40, v48)
							if v50 != v40 {
							} else {
								v52 = v48
								F___wait(m, v27, int32(0), v52)
								mBase = m.M
							}
						}
						v56 = int32(0)
						v58 = base.AtomicRmwCmpxchg32(m, v27, v56, v56, v35)
						if v58 != 0 {
							v40 = v58
							continue
						} else {
							break
						}
						break
					}
				}
			}
			v69 = int32(1)
		}
		v72 = base.B2i32(v69 == int32(0))
	} else {
		v72 = v6
	}
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v75&int32(128) != 0 {
		v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		if v80 == v81 {
			v83 = int32(1)
		} else {
			v83 = int32(2)
		}
		v84 = v83
	} else {
		v84 = v6
	}
	v85 = m.T0[v73].(func(*base.Module, int32, int64, int32) int64)(m, l0, int64(0), v84)
	mBase = m.M
	if v85 < int64(0) {
		v102 = v85
	} else {
		v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v88 != 0 {
			v94 = v88
			v95 = int32(4)
			v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+l0)), 0, 4)))
			v102 = v85 + base.I64_extend_i32_s(v97-v94)
		} else {
			v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			if v90 == int32(0) {
				v102 = v85
			} else {
				v94 = v90
				v95 = int32(20)
				v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+l0)), 0, 4)))
				v102 = v85 + base.I64_extend_i32_s(v97-v94)
			}
		}
	}
	if v72 == int32(0) {
		v107 = l0 + int32(72)
		for {
			v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
			v111 = int32(0)
			v113 = base.AtomicRmwCmpxchg32(m, v107, v111, v110, v111)
			if v110 != v113 {
				continue
			} else {
				break
			}
			break
		}
		if v110&int32(1073741824) != 0 {
			F___wasilibc_futex_wake_wasix(m, v107, int32(1))
			mBase = m.M
		} else {
		}
	} else {
	}
	if int64(2147483648) <= v102 {
		v121 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4))) = int32(61)
		return int32(-1)
	} else {
		return base.I32_wrap_i64(v102)
	}
}
func F_fwrite(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v124 int32
	_ = v124
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v170 int32
	_ = v170
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	v5 = int32(0)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 72, 4)))
	if v11 < v5 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v76 = int32(1)
	goto L3
L2:
	;
	v19 = m.G1
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(4))), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 72, 4)))
	if v23 == v24&int32(-1073741825) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v77 = l1 * l2
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	if v78 != 0 {
		goto L21
	} else {
		goto L22
	}
L4:
	;
	v76 = base.B2i32(v73 == int32(0))
	goto L3
L5:
	;
	v73 = int32(0)
	goto L4
L6:
	;
	goto L7
L7:
	;
	v31 = l3 + int32(72)
	v32 = int32(0)
	v34 = base.AtomicRmwCmpxchg32(m, v31, v32, v32, v23)
	if v34 == v32 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v73 = int32(1)
	goto L4
L9:
	;
	v37 = int32(0)
	v39 = v23 | int32(1073741824)
	v41 = base.AtomicRmwCmpxchg32(m, v31, v37, v37, v39)
	if v41 == v37 {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v44 = v41
	goto L11
L11:
	;
	if v44&int32(1073741824) != 0 {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	goto L8
L13:
	;
	v60 = int32(0)
	v62 = base.AtomicRmwCmpxchg32(m, v31, v60, v60, v39)
	if v62 != 0 {
		v44 = v62
		goto L11
	} else {
		goto L19
	}
L14:
	;
	F___wait(m, v31, int32(0), v56)
	mBase = m.M
	goto L13
L15:
	;
	v56 = v44
	goto L14
L16:
	;
	goto L17
L17:
	;
	v52 = v44 | int32(1073741824)
	v54 = base.AtomicRmwCmpxchg32(m, v31, int32(0), v44, v52)
	if v54 != v44 {
		goto L13
	} else {
		goto L18
	}
L18:
	;
	v56 = v52
	goto L14
L19:
	;
	goto L12
L20:
	;
	if v76 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L21:
	;
	v104 = v78
	goto L23
L22:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 68, 4))) = v80 - int32(1) | v80
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v85&int32(8) != 0 {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	if base.Ui32(v104-v105) < base.Ui32(v77) {
		goto L29
	} else {
		goto L30
	}
L24:
	;
	if v102 != 0 {
		v170 = v5
		goto L20
	} else {
		goto L28
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v85 | int32(32)
	v102 = int32(-1)
	goto L24
L26:
	;
	goto L27
L27:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 8))) = int64(0)
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4))) = v94
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4))) = v94
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4))) = v94 + v97
	v102 = int32(0)
	goto L24
L28:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	v104 = v103
	goto L23
L29:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4)))
	v109 = m.T0[v108].(func(*base.Module, int32, int32, int32) int32)(m, l3, l0, v77)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	goto L31
L31:
	;
	if v77 == int32(0) {
		v148 = l0
		v155 = v5
		v156 = v105
		v158 = v77
		goto L34
	} else {
		goto L35
	}
L32:
	;
	return int32(0)
L33:
	;
	v170 = v109
	goto L20
L34:
	;
	if v158 != 0 {
		goto L44
	} else {
		goto L45
	}
L35:
	;
	v115 = int32(0)
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 76, 4)))
	if v116 < v115 {
		v148 = l0
		v155 = v5
		v156 = v105
		v158 = v77
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v124 = v115
	goto L38
L37:
	;
	v139 = v124 + v77
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4)))
	v141 = m.T0[v140].(func(*base.Module, int32, int32, int32) int32)(m, l3, l0, v139)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L32
	} else {
		goto L42
	}
L38:
	;
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124+(l0+v77)-int32(1))), 0, 1))))
	if v133 == int32(10) {
		goto L37
	} else {
		goto L40
	}
L39:
	;
	v148 = l0
	v155 = v5
	v156 = v105
	v158 = v77
	goto L34
L40:
	;
	v137 = v124 - int32(1)
	if v77+v137 != 0 {
		v124 = v137
		goto L38
	} else {
		goto L41
	}
L41:
	;
	goto L39
L42:
	;
	if base.Ui32(v141) < base.Ui32(v139) {
		v170 = v141
		goto L20
	} else {
		goto L43
	}
L43:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v148 = l0 + v139
	v155 = v139
	v156 = v145
	v158 = int32(0) - v124
	goto L34
L44:
	;
	base.MemoryCopy(m, v156, v148, v158)
	goto L46
L45:
	;
	goto L46
L46:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4))) = v160 + v158
	v170 = v158 + v155
	goto L20
L47:
	;
	v178 = l3 + int32(72)
	goto L51
L48:
	;
	goto L49
L49:
	;
	if v77 == v170 {
		goto L57
	} else {
		goto L58
	}
L50:
	;
	goto L49
L51:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4)))
	v182 = int32(0)
	v184 = base.AtomicRmwCmpxchg32(m, v178, v182, v181, v182)
	if v181 != v184 {
		goto L51
	} else {
		goto L53
	}
L52:
	;
	if v181&int32(1073741824) != 0 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	goto L52
L54:
	;
	F___wasilibc_futex_wake_wasix(m, v178, int32(1))
	mBase = m.M
	goto L56
L55:
	;
	goto L56
L56:
	;
	goto L50
L57:
	;
	if l1 != 0 {
		goto L60
	} else {
		goto L61
	}
L58:
	;
	goto L59
L59:
	;
	v194 = base.I32_div_u_s(v170, l1)
	return v194
L60:
	;
	v192 = l2
	goto L62
L61:
	;
	v192 = int32(0)
	goto L62
L62:
	;
	return v192
}
