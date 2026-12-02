package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_RestartHandshakeHash(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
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
	v6 = m.G0
	v8 = v6 - int32(192)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 188, 4))) = int32(254)
	v14 = F_BuildCertHashes(m, l0, v8+int32(8))
	mBase = m.M
	if v14 != 0 {
		v43 = v14
		m.G0 = v8 + int32(192)
		return v43
	} else {
		v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
		switch v17 - int32(4) {
		case 0:
			v22 = v8 + int32(44)
			v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
			v29 = v22
			v30 = v23
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 191, 1))) = uint8(v30)
			v32 = F_InitHandshakeHashes(m, l0)
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return int32(0)
			} else {
				if v32 != 0 {
					v43 = v32
					m.G0 = v8 + int32(192)
					return v43
				} else {
					v39 = F_HashRaw(m, l0, v8+int32(188), int32(4))
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						return int32(0)
					} else {
						if v39 != 0 {
							v43 = v39
							m.G0 = v8 + int32(192)
							return v43
						} else {
							v41 = F_HashRaw(m, l0, v29, v30)
							mBase = m.M
							v42 = m.ExcPending
							if v42 != 0 {
								return int32(0)
							} else {
								v43 = v41
								m.G0 = v8 + int32(192)
								return v43
							}
						}
					}
				}
			}
		case 1:
			v22 = v8 + int32(76)
			v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
			v29 = v22
			v30 = v23
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 191, 1))) = uint8(v30)
			v32 = F_InitHandshakeHashes(m, l0)
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return int32(0)
			} else {
				if v32 != 0 {
					v43 = v32
					m.G0 = v8 + int32(192)
					return v43
				} else {
					v39 = F_HashRaw(m, l0, v8+int32(188), int32(4))
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						return int32(0)
					} else {
						if v39 != 0 {
							v43 = v39
							m.G0 = v8 + int32(192)
							return v43
						} else {
							v41 = F_HashRaw(m, l0, v29, v30)
							mBase = m.M
							v42 = m.ExcPending
							if v42 != 0 {
								return int32(0)
							} else {
								v43 = v41
								m.G0 = v8 + int32(192)
								return v43
							}
						}
					}
				}
			}
		default:
			v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
			if v25 != 0 {
				v43 = int32(-173)
				m.G0 = v8 + int32(192)
				return v43
			} else {
				v26 = int32(0)
				v29 = v26
				v30 = v26
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 191, 1))) = uint8(v30)
				v32 = F_InitHandshakeHashes(m, l0)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int32(0)
				} else {
					if v32 != 0 {
						v43 = v32
						m.G0 = v8 + int32(192)
						return v43
					} else {
						v39 = F_HashRaw(m, l0, v8+int32(188), int32(4))
						mBase = m.M
						v40 = m.ExcPending
						if v40 != 0 {
							return int32(0)
						} else {
							if v39 != 0 {
								v43 = v39
								m.G0 = v8 + int32(192)
								return v43
							} else {
								v41 = F_HashRaw(m, l0, v29, v30)
								mBase = m.M
								v42 = m.ExcPending
								if v42 != 0 {
									return int32(0)
								} else {
									v43 = v41
									m.G0 = v8 + int32(192)
									return v43
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_read_block(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int64
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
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
	var v32 int32
	_ = v32
	var v33 int64
	_ = v33
	var v34 int64
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	if l2 != 0 {
		v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 8))) = v10 + int64(1)
		v15 = l0 + int32(108)
		v16 = F___pthread_mutex_unlock(m, v15)
		mBase = m.M
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v17
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
		v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = v20
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v22
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4)))
		v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, v8+int32(8))
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return
		} else {
			if v27 != 0 {
				v40 = v27
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 28, 4)))
				v47 = m.T0[v46].(func(*base.Module, int32, int32) int32)(m, base.B2i32(v40 != int32(0)), v8+int32(8))
				mBase = m.M
				v48 = m.ExcPending
				if v48 != 0 {
					return
				} else {
					v49 = F___pthread_mutex_lock(m, v15)
					mBase = m.M
					v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 2))))
					if v47 != 0 {
						v52 = v50 | int32(1)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 2))) = uint16(v52)
						v54 = m.G1
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(368))), 0, 4)))
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 2))) = uint16(v58)
					} else {
						v61 = v50 | int32(2)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 2))) = uint16(v61)
					}
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
					if v63 == int32(0) {
					} else {
						v67 = l1 + int32(40)
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 84, 4)))
						v75 = v73
						for {
							v81 = F_pthread_cond_signal(m, v75+int32(4))
							mBase = m.M
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 84, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 84, 4))) = int32(0)
							if v75 != v72 {
								v75 = v82
								continue
							} else {
								break
							}
							break
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = int32(0)
					}
					m.G0 = v8 + int32(32)
					return
				}
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 20, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
				v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 56, 8)))
				v34 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
				v37 = F_my_pread(m, v30, v31, v32, v33<<(uint(v34)%64), v36)
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return
				} else {
					v40 = v37
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 28, 4)))
					v47 = m.T0[v46].(func(*base.Module, int32, int32) int32)(m, base.B2i32(v40 != int32(0)), v8+int32(8))
					mBase = m.M
					v48 = m.ExcPending
					if v48 != 0 {
						return
					} else {
						v49 = F___pthread_mutex_lock(m, v15)
						mBase = m.M
						v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 2))))
						if v47 != 0 {
							v52 = v50 | int32(1)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 2))) = uint16(v52)
							v54 = m.G1
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(368))), 0, 4)))
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 2))) = uint16(v58)
						} else {
							v61 = v50 | int32(2)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 2))) = uint16(v61)
						}
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
						if v63 == int32(0) {
						} else {
							v67 = l1 + int32(40)
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 84, 4)))
							v75 = v73
							for {
								v81 = F_pthread_cond_signal(m, v75+int32(4))
								mBase = m.M
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 84, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 84, 4))) = int32(0)
								if v75 != v72 {
									v75 = v82
									continue
								} else {
									break
								}
								break
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = int32(0)
						}
						m.G0 = v8 + int32(32)
						return
					}
				}
			}
		}
	} else {
		v89 = l1 + int32(40)
		v90 = m.G1
		v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+int32(368))), 0, 4)))
		v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
		if v95 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 84, 4))) = v93
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = v93
		} else {
			v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 84, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 84, 4))) = v100
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 84, 4))) = v93
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = v93
		}
		for {
			v114 = F___pthread_cond_timedwait(m, v93+int32(4), l0+int32(108), int32(0))
			mBase = m.M
			v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 84, 4)))
			if v115 != 0 {
				continue
			} else {
				break
			}
			break
		}
		m.G0 = v8 + int32(32)
		return
	}
}
func F_read_number(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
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
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v101 int32
	_ = v101
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v157 int32
	_ = v157
	v8 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v8
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if l2 < v8 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v38 = base.B2i32(base.Ui32(l1) <= base.Ui32(v35))
	if base.Ui32(l1) <= base.Ui32(v35) {
		v157 = v8
		goto L8
	} else {
		goto L9
	}
L2:
	;
	v34 = l3
	v35 = v32
	v36 = v33
	v37 = v8
	goto L1
L3:
	;
	v32 = v16
	v33 = int32(0)
	goto L2
L4:
	;
	if base.Ui32(l1) <= base.Ui32(v16) {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	switch v20 - int32(43) {
	case 0:
		goto L7
	default:
		v34 = l3
		v35 = v16
		v36 = v8
		v37 = v8
		goto L1
	case 2:
		goto L6
	}
L6:
	;
	v28 = int32(1)
	v32 = v16 + v28
	v33 = v28
	goto L2
L7:
	;
	v23 = int32(1)
	v34 = l3 - l2
	v35 = v16 + v23
	v36 = v23
	v37 = v23
	goto L1
L8:
	;
	return v157
L9:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v39-int32(48))&int32(255)) {
		v157 = v8
		goto L8
	} else {
		goto L10
	}
L10:
	;
	if base.Ui32(l1) <= base.Ui32(v35) {
		v110 = v35
		v111 = v8
		goto L12
	} else {
		goto L13
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v140
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v141
	v157 = v142
	goto L8
L12:
	;
	v116 = int32(1)
	if v36 == int32(0) {
		v140 = v110
		v141 = v111
		v142 = v116
		goto L11
	} else {
		goto L26
	}
L13:
	;
	v53 = v35
	v54 = v8
	goto L14
L14:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v59-int32(48))&int32(255)) {
		v110 = v53
		v111 = v54
		goto L12
	} else {
		goto L16
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = l4
	v76 = int32(0)
	v78 = v53 + int32(1)
	if base.Ui32(l1) <= base.Ui32(v78) {
		v140 = v78
		v141 = v70
		v142 = v76
		goto L11
	} else {
		goto L21
	}
L16:
	;
	v70 = v54*int32(10) + v59 - int32(48)
	if base.Ui32(v70) <= base.Ui32(v34) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v73 = v53 + int32(1)
	if base.Ui32(l1) <= base.Ui32(v73) {
		v110 = v73
		v111 = v70
		goto L12
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	goto L15
L20:
	;
	v53 = v73
	v54 = v70
	goto L14
L21:
	;
	v87 = v78
	goto L22
L22:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v93-int32(48))&int32(255)) {
		v140 = v87
		v141 = v70
		v142 = v76
		goto L11
	} else {
		goto L24
	}
L23:
	;
	v140 = l1
	v141 = v70
	v142 = v76
	goto L11
L24:
	;
	v101 = v87 + int32(1)
	if base.Ui32(v101) < base.Ui32(l1) {
		v87 = v101
		goto L22
	} else {
		goto L25
	}
L25:
	;
	goto L23
L26:
	;
	if v111 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(126)
	v123 = int32(0)
	v140 = v110
	v141 = v123
	v142 = v123
	goto L11
L28:
	;
	goto L29
L29:
	;
	if v37 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v140 = v110
	v141 = l2 + v111
	v142 = v116
	goto L11
L31:
	;
	goto L32
L32:
	;
	if base.Ui32(l2) < base.Ui32(v111) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(115)
	v140 = v110
	v141 = v111
	v142 = int32(0)
	goto L11
L34:
	;
	goto L35
L35:
	;
	v140 = v110
	v141 = l2 - v111 + int32(1)
	v142 = v116
	goto L11
}
func F_read_obj(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = int64(4294967298)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v14 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = int32(7)
	v21 = l0 - int32(-64)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v22&int32(512) == int32(0) {
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
		if base.Ui32(v25) < base.Ui32(v33) {
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+v36*v25)), 0, 4))) = int32(7)
			v65 = int32(0)
			m.G0 = v8 + int32(16)
			return v65
		} else {
			v42 = int32(0)
			v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 93, 1))))
			if v43&int32(2) != 0 {
				v65 = v42
				m.G0 = v8 + int32(16)
				return v65
			} else {
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
				v47 = F_mem_root_allocate_dynamic(m, v46, v21, v25)
				mBase = m.M
				v50 = m.ExcPending
				if v50 != 0 {
					return int32(0)
				} else {
					if v47 != 0 {
						v65 = v42
					} else {
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v51 + int32(1)
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						if v55 == int32(0) {
							v65 = v42
						} else {
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
							base.MemoryCopy(m, v58+v55*v25, v8+int32(12), v55)
							v65 = v42
						}
					}
					m.G0 = v8 + int32(16)
					return v65
				}
			}
		}
	} else {
		if v25 < int32(32) {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
			if base.Ui32(v25) < base.Ui32(v33) {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+v36*v25)), 0, 4))) = int32(7)
				v65 = int32(0)
				m.G0 = v8 + int32(16)
				return v65
			} else {
				v42 = int32(0)
				v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 93, 1))))
				if v43&int32(2) != 0 {
					v65 = v42
					m.G0 = v8 + int32(16)
					return v65
				} else {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
					v47 = F_mem_root_allocate_dynamic(m, v46, v21, v25)
					mBase = m.M
					v50 = m.ExcPending
					if v50 != 0 {
						return int32(0)
					} else {
						if v47 != 0 {
							v65 = v42
						} else {
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v51 + int32(1)
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
							if v55 == int32(0) {
								v65 = v42
							} else {
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
								base.MemoryCopy(m, v58+v55*v25, v8+int32(12), v55)
								v65 = v42
							}
						}
						m.G0 = v8 + int32(16)
						return v65
					}
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(-7)
			v65 = int32(1)
			m.G0 = v8 + int32(16)
			return v65
		}
	}
}
func F_read_repeat_counts(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v59 int32
	_ = v59
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v153 int32
	_ = v153
	var v162 int32
	_ = v162
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v184 int32
	_ = v184
	var v192 int32
	_ = v192
	var v205 int32
	_ = v205
	var v211 int32
	_ = v211
	var v219 int32
	_ = v219
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v284 int32
	_ = v284
	var v291 int32
	_ = v291
	var v299 int32
	_ = v299
	var v306 int32
	_ = v306
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v329 int32
	_ = v329
	var v336 int32
	_ = v336
	var v343 int32
	_ = v343
	var v350 int32
	_ = v350
	var v357 int32
	_ = v357
	var v366 int32
	_ = v366
	var v372 int32
	_ = v372
	var v380 int32
	_ = v380
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v423 int32
	_ = v423
	var v434 int32
	_ = v434
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v451 int32
	_ = v451
	var v457 int32
	_ = v457
	var v465 int32
	_ = v465
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v521 int32
	_ = v521
	var v527 int32
	_ = v527
	var v534 int32
	_ = v534
	var v541 int32
	_ = v541
	var v548 int32
	_ = v548
	var v556 int32
	_ = v556
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v573 int32
	_ = v573
	var v581 int32
	_ = v581
	var v593 int32
	_ = v593
	var v597 int32
	_ = v597
	var v599 int32
	_ = v599
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v617 int32
	_ = v617
	var v623 int32
	_ = v623
	var v626 int32
	_ = v626
	var v629 int32
	_ = v629
	var v642 int32
	_ = v642
	var v645 int32
	_ = v645
	var v649 int32
	_ = v649
	var v660 int32
	_ = v660
	var v664 int32
	_ = v664
	var v668 int32
	_ = v668
	var v670 int32
	_ = v670
	var v678 int32
	_ = v678
	var v685 int32
	_ = v685
	var v693 int32
	_ = v693
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v703 int32
	_ = v703
	var v706 int32
	_ = v706
	var v719 int32
	_ = v719
	var v721 int32
	_ = v721
	var v730 int32
	_ = v730
	var v733 int32
	_ = v733
	var v747 int32
	_ = v747
	var v751 int32
	_ = v751
	var v760 int32
	_ = v760
	var v767 int32
	_ = v767
	var v774 int32
	_ = v774
	var v781 int32
	_ = v781
	var v791 int32
	_ = v791
	var v799 int32
	_ = v799
	var v803 int32
	_ = v803
	var v816 int32
	_ = v816
	v6 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = int32(65536)
	if base.Ui32(v17) < base.Ui32(l1) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	if base.Ui32(l1) <= base.Ui32(v98) {
		v816 = v6
		goto L18
	} else {
		goto L19
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v28
	v59 = int32(1)
	if base.Ui32(int32(9)) < base.Ui32((v35-int32(48))&int32(255)) {
		goto L10
	} else {
		goto L11
	}
L3:
	;
	v28 = v17
	goto L6
L4:
	;
	v49 = v17
	goto L5
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v49
	v97 = v49
	v98 = v49
	v100 = v6
	v103 = int32(1)
	goto L1
L6:
	;
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
	if base.B2i32(v35 != int32(32))&base.B2i32(v35 != int32(9)) != 0 {
		goto L2
	} else {
		goto L8
	}
L7:
	;
	v49 = l1
	goto L5
L8:
	;
	v42 = v28 + int32(1)
	if v42 != l1 {
		v28 = v42
		goto L6
	} else {
		goto L9
	}
L9:
	;
	goto L7
L10:
	;
	v97 = v28
	v98 = v28
	v100 = v59
	v103 = int32(1)
	goto L1
L11:
	;
	goto L12
L12:
	;
	v68 = v28 + int32(1)
	if base.Ui32(l1) <= base.Ui32(v68) {
		v97 = v28
		v98 = v68
		v100 = v59
		v103 = v6
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v76 = v68
	goto L14
L14:
	;
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))))
	if base.Ui32(int32(10)) <= base.Ui32((v82-int32(48))&int32(255)) {
		v97 = v28
		v98 = v76
		v100 = v59
		v103 = v6
		goto L1
	} else {
		goto L16
	}
L15:
	;
	v97 = v28
	v98 = v90
	v100 = v59
	v103 = v6
	goto L1
L16:
	;
	v90 = v76 + int32(1)
	if base.Ui32(v90) < base.Ui32(l1) {
		v76 = v90
		goto L14
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	m.G0 = v15 + int32(16)
	return v816
L19:
	;
	v111 = v98
	goto L21
L20:
	;
	v233 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v233
	if v100 == v233 {
		goto L65
	} else {
		goto L66
	}
L21:
	;
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 1))))
	switch v117 - int32(32) {
	case 0:
		goto L24
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		v816 = v6
		goto L18
	case 12:
		goto L23
	default:
		goto L25
	}
L22:
	;
	v130 = v111 + int32(1)
	if base.Ui32(l1) <= base.Ui32(v130) {
		v816 = v6
		goto L18
	} else {
		goto L30
	}
L23:
	;
	goto L22
L24:
	;
	v127 = v111 + int32(1)
	if v127 != l1 {
		v111 = v127
		goto L21
	} else {
		goto L29
	}
L25:
	;
	if v117 == int32(9) {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	if v117 != int32(125) {
		v816 = v6
		goto L18
	} else {
		goto L27
	}
L27:
	;
	if v103 == int32(0) {
		goto L20
	} else {
		goto L28
	}
L28:
	;
	v816 = v6
	goto L18
L29:
	;
	v816 = v6
	goto L18
L30:
	;
	v138 = v130
	goto L31
L31:
	;
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 1))))
	if base.B2i32(v144 != int32(32))&base.B2i32(v144 != int32(9)) == int32(0) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	if base.Ui32((v144-int32(48))&int32(255)) <= base.Ui32(int32(9)) {
		goto L38
	} else {
		goto L39
	}
L33:
	;
	v153 = v138 + int32(1)
	if base.Ui32(v153) < base.Ui32(l1) {
		v138 = v153
		goto L31
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	goto L32
L36:
	;
	v816 = v6
	goto L18
L37:
	;
	if base.Ui32(l1) <= base.Ui32(v192) {
		v816 = v6
		goto L18
	} else {
		goto L47
	}
L38:
	;
	v162 = v138 + int32(1)
	if base.Ui32(l1) <= base.Ui32(v162) {
		v192 = v162
		goto L37
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	if v103 != 0 {
		v816 = v6
		goto L18
	} else {
		goto L46
	}
L41:
	;
	v170 = v162
	goto L42
L42:
	;
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 1))))
	if base.Ui32(int32(10)) <= base.Ui32((v176-int32(48))&int32(255)) {
		v192 = v170
		goto L37
	} else {
		goto L44
	}
L43:
	;
	v192 = v184
	goto L37
L44:
	;
	v184 = v170 + int32(1)
	if base.Ui32(v184) < base.Ui32(l1) {
		v170 = v184
		goto L42
	} else {
		goto L45
	}
L45:
	;
	goto L43
L46:
	;
	v192 = v138
	goto L37
L47:
	;
	v205 = v192
	goto L48
L48:
	;
	v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 1))))
	if v211 == int32(9) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v816 = v6
	goto L18
L50:
	;
	v219 = v205 + int32(1)
	if v219 != l1 {
		v205 = v219
		goto L48
	} else {
		goto L54
	}
L51:
	;
	if v211 == int32(32) {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	if v211 != int32(125) {
		v816 = v6
		goto L18
	} else {
		goto L53
	}
L53:
	;
	goto L20
L54:
	;
	goto L49
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v799
	v816 = v803
	goto L18
L56:
	;
	if base.Ui32(l1) <= base.Ui32(v747) {
		v781 = v747
		goto L157
	} else {
		goto L158
	}
L57:
	;
	if v733 == int32(0) {
		v747 = v730
		v751 = v573
		goto L56
	} else {
		goto L156
	}
L58:
	;
	v730 = v719
	v733 = v721
	goto L57
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v703
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v706
	v730 = v703
	v733 = base.B2i32(v706 < v573)
	goto L57
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v573
	v747 = v569
	v751 = v573
	goto L56
L61:
	;
	v695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if v696 != 0 {
		v799 = v695
		v803 = v6
		goto L55
	} else {
		goto L155
	}
L62:
	;
	if v570&int32(255) == int32(125) {
		goto L60
	} else {
		goto L130
	}
L63:
	;
	v563 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 0, 1))))
	v569 = v556
	v570 = v563
	v573 = v560
	goto L62
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v250
	v534 = v250
	goto L126
L65:
	;
	v329 = v97 + int32(1)
	if base.Ui32(l1) <= base.Ui32(v329) {
		v357 = v329
		goto L83
	} else {
		goto L84
	}
L66:
	;
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 1))))
	if base.Ui32((v237-int32(58))&int32(255)) < base.Ui32(int32(246)) {
		goto L65
	} else {
		goto L67
	}
L67:
	;
	if base.Ui32(l1) <= base.Ui32(v97) {
		v320 = v97
		v324 = v6
		goto L68
	} else {
		goto L69
	}
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v320
	v556 = v320
	v560 = v324
	goto L63
L69:
	;
	v250 = v97
	v254 = v6
	goto L70
L70:
	;
	v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v257-int32(48))&int32(255)) {
		goto L64
	} else {
		goto L72
	}
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(105)
	v277 = v250 + int32(1)
	if base.Ui32(l1) <= base.Ui32(v277) {
		v306 = v277
		goto L77
	} else {
		goto L78
	}
L72:
	;
	v268 = v254*int32(10) + v257 - int32(48)
	if base.Ui32(v268) < base.Ui32(int32(65536)) {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v272 = v250 + int32(1)
	if base.Ui32(l1) <= base.Ui32(v272) {
		v320 = v272
		v324 = v268
		goto L68
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	goto L71
L76:
	;
	v250 = v272
	v254 = v268
	goto L70
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v306
	v799 = v306
	v803 = int32(0)
	goto L55
L78:
	;
	v284 = v277
	goto L79
L79:
	;
	v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v291-int32(48))&int32(255)) {
		v306 = v284
		goto L77
	} else {
		goto L81
	}
L80:
	;
	v306 = l1
	goto L77
L81:
	;
	v299 = v284 + int32(1)
	if base.Ui32(v299) < base.Ui32(l1) {
		v284 = v299
		goto L79
	} else {
		goto L82
	}
L82:
	;
	goto L80
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v357
	v366 = v15 + int32(12)
	v372 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v372
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4)))
	goto L92
L84:
	;
	v336 = v329
	goto L85
L85:
	;
	v343 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 1))))
	if base.B2i32(v343 != int32(32))&base.B2i32(v343 != int32(9)) != 0 {
		v357 = v336
		goto L83
	} else {
		goto L87
	}
L86:
	;
	v357 = l1
	goto L83
L87:
	;
	v350 = v336 + int32(1)
	if v350 != l1 {
		v336 = v350
		goto L85
	} else {
		goto L88
	}
L88:
	;
	goto L86
L89:
	;
	if v521 == int32(0) {
		goto L61
	} else {
		goto L125
	}
L90:
	;
	v402 = base.B2i32(base.Ui32(l1) <= base.Ui32(v380))
	if base.Ui32(l1) <= base.Ui32(v380) {
		v521 = v372
		goto L97
	} else {
		goto L98
	}
L91:
	;
	goto L90
L92:
	;
	goto L91
L97:
	;
	goto L89
L98:
	;
	v403 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v403-int32(48))&int32(255)) {
		v521 = v372
		goto L97
	} else {
		goto L99
	}
L99:
	;
	if base.Ui32(l1) <= base.Ui32(v380) {
		v474 = v380
		v475 = v372
		goto L101
	} else {
		goto L102
	}
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4))) = v504
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(8))), 0, 4))) = v505
	v521 = v506
	goto L97
L101:
	;
	v504 = v474
	v505 = v475
	v506 = int32(1)
	goto L100
L102:
	;
	v417 = v380
	v418 = v372
	goto L103
L103:
	;
	v423 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v423-int32(48))&int32(255)) {
		v474 = v417
		v475 = v418
		goto L101
	} else {
		goto L105
	}
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(105)
	v440 = int32(0)
	v442 = v417 + int32(1)
	if base.Ui32(l1) <= base.Ui32(v442) {
		v504 = v442
		v505 = v434
		v506 = v440
		goto L100
	} else {
		goto L110
	}
L105:
	;
	v434 = v418*int32(10) + v423 - int32(48)
	if base.Ui32(v434) <= base.Ui32(int32(65535)) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v437 = v417 + int32(1)
	if base.Ui32(l1) <= base.Ui32(v437) {
		v474 = v437
		v475 = v434
		goto L101
	} else {
		goto L109
	}
L107:
	;
	goto L108
L108:
	;
	goto L104
L109:
	;
	v417 = v437
	v418 = v434
	goto L103
L110:
	;
	v451 = v442
	goto L111
L111:
	;
	v457 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v457-int32(48))&int32(255)) {
		v504 = v451
		v505 = v434
		v506 = v440
		goto L100
	} else {
		goto L113
	}
L112:
	;
	v504 = l1
	v505 = v434
	v506 = v440
	goto L100
L113:
	;
	v465 = v451 + int32(1)
	if base.Ui32(v465) < base.Ui32(l1) {
		v451 = v465
		goto L111
	} else {
		goto L114
	}
L114:
	;
	goto L112
L125:
	;
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v747 = v527
	v751 = v6
	goto L56
L126:
	;
	v541 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 0, 1))))
	if base.B2i32(v541 != int32(32))&base.B2i32(v541 != int32(9)) != 0 {
		v569 = v534
		v570 = v541
		v573 = v254
		goto L62
	} else {
		goto L128
	}
L127:
	;
	v556 = v548
	v560 = v254
	goto L63
L128:
	;
	v548 = v534 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v548
	if base.Ui32(v548) < base.Ui32(l1) {
		v534 = v548
		goto L126
	} else {
		goto L129
	}
L129:
	;
	goto L127
L130:
	;
	v581 = v569 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v581
	if base.Ui32(v581) < base.Ui32(l1) {
		goto L132
	} else {
		goto L133
	}
L131:
	;
	v626 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v626
	v629 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v629-int32(48))&int32(255)) {
		v719 = v593
		v721 = v626
		goto L58
	} else {
		goto L139
	}
L132:
	;
	v593 = v581
	v597 = v569 ^ int32(-1) + l1
	goto L135
L133:
	;
	v617 = v581
	goto L134
L134:
	;
	v623 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v623
	v719 = v617
	v721 = v623
	goto L58
L135:
	;
	v599 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 0, 1))))
	if base.B2i32(v599 != int32(32))&base.B2i32(v599 != int32(9)) != 0 {
		goto L131
	} else {
		goto L137
	}
L136:
	;
	v617 = v606
	goto L134
L137:
	;
	v605 = int32(1)
	v606 = v593 + v605
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v606
	if l1 != v606 {
		v593 = v606
		v597 = v597 - v605
		goto L135
	} else {
		goto L138
	}
L138:
	;
	goto L136
L139:
	;
	if base.Ui32(l1) <= base.Ui32(v593) {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	v703 = v593
	v706 = v626
	goto L59
L141:
	;
	goto L142
L142:
	;
	v642 = v593
	v645 = v626
	goto L143
L143:
	;
	v649 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v649-int32(48))&int32(255)) {
		v703 = v642
		v706 = v645
		goto L59
	} else {
		goto L145
	}
L144:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(105)
	v668 = int32(0)
	v670 = v642 + int32(1)
	if base.Ui32(l1) <= base.Ui32(v670) {
		v799 = v670
		v803 = v668
		goto L55
	} else {
		goto L150
	}
L145:
	;
	v660 = v645*int32(10) + v649 - int32(48)
	if base.Ui32(v660) < base.Ui32(int32(65536)) {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v664 = v642 + int32(1)
	if base.Ui32(l1) <= base.Ui32(v664) {
		v703 = v664
		v706 = v660
		goto L59
	} else {
		goto L149
	}
L147:
	;
	goto L148
L148:
	;
	goto L144
L149:
	;
	v642 = v664
	v645 = v660
	goto L143
L150:
	;
	v678 = v670
	goto L151
L151:
	;
	v685 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v685-int32(48))&int32(255)) {
		v799 = v678
		v803 = v668
		goto L55
	} else {
		goto L153
	}
L152:
	;
	v799 = v593 + v597
	v803 = v668
	goto L55
L153:
	;
	v693 = v678 + int32(1)
	if base.Ui32(v693) < base.Ui32(l1) {
		v678 = v693
		goto L151
	} else {
		goto L154
	}
L154:
	;
	goto L152
L155:
	;
	v747 = v695
	v751 = v6
	goto L56
L156:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(104)
	v799 = v730
	v803 = int32(0)
	goto L55
L157:
	;
	if l2 != 0 {
		goto L163
	} else {
		goto L164
	}
L158:
	;
	v760 = v747
	goto L159
L159:
	;
	v767 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 0, 1))))
	if base.B2i32(v767 != int32(32))&base.B2i32(v767 != int32(9)) != 0 {
		v781 = v760
		goto L157
	} else {
		goto L161
	}
L160:
	;
	v781 = l1
	goto L157
L161:
	;
	v774 = v760 + int32(1)
	if v774 != l1 {
		v760 = v774
		goto L159
	} else {
		goto L162
	}
L162:
	;
	goto L160
L163:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v751
	goto L165
L164:
	;
	goto L165
L165:
	;
	if l3 != 0 {
		goto L166
	} else {
		goto L167
	}
L166:
	;
	v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v791
	goto L168
L167:
	;
	goto L168
L168:
	;
	v799 = v781 + int32(1)
	v803 = int32(1)
	goto L55
}
func F_recursive_free(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l1 != 0 {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	F_my_free(m, v21)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L10
	} else {
		goto L13
	}
L5:
	;
	v8 = int32(0)
	goto L8
L6:
	;
	goto L7
L7:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(4))), 0, 4)))
	v21 = v20
	goto L4
L8:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v8)), 0, 4)))
	F_recursive_free(m, v11, l1-int32(1))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v21 = l0
	goto L4
L10:
	;
	return
L11:
	;
	v15 = v8 + int32(4)
	if v15 != int32(1024) {
		v8 = v15
		goto L8
	} else {
		goto L12
	}
L12:
	;
	goto L9
L13:
	;
	goto L3
}
func F_replace_data_file(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v26 int64
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v38 int32
	_ = v38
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
	var v44 int32
	_ = v44
	var v47 int64
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	v8 = m.G0
	v10 = v8 - int32(1040)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v14 = F_my_close(m, l2, int32(0))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 292, 4))) = int32(-1)
		v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 1))))
		if v20&int32(4) != 0 {
			v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2880, 8)))
			F_my_create_backup_name(m, v10+int32(528), int32(8951523), v26)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 460, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v29
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v10 + int32(528)
				F_my_printf_error(m, int32(1296), int32(8905172), int32(1088), v10)
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return int32(0)
				} else {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 468, 4)))
					if v40 != 0 {
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 796, 4)))
						v42 = F___wrap_munmap(m, v40, v41)
						mBase = m.M
						v43 = m.ExcPending
						if v43 != 0 {
							return int32(0)
						} else {
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 468, 4))) = int32(0)
							v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2880, 8)))
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 4)))
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 460, 4)))
							v55 = F_fn_format(m, v10+int32(528), v51, int32(8951523), int32(8784923), int32(38))
							mBase = m.M
							v56 = m.ExcPending
							if v56 != 0 {
								return int32(0)
							} else {
								v59 = v10 + int32(528)
								v67 = F_fn_format(m, v10+int32(16), v59, int32(8951523), int32(8786350), int32(6))
								mBase = m.M
								v68 = m.ExcPending
								if v68 != 0 {
									return int32(0)
								} else {
									v75 = F_my_redel(m, v59, v67, v47, v48<<(uint(int32(6))%32)&int32(256)|int32(48))
									mBase = m.M
									v76 = m.ExcPending
									if v76 != 0 {
										return int32(0)
									} else {
										if v75 == int32(0) {
											v79 = F_mi_open_datafile(m, l1, v12)
											mBase = m.M
											v80 = m.ExcPending
											if v80 != 0 {
												return int32(0)
											} else {
												v83 = base.B2i32(v79 != int32(0))
												m.G0 = v10 + int32(1040)
												return v83
											}
										} else {
											v83 = int32(1)
											m.G0 = v10 + int32(1040)
											return v83
										}
									}
								}
							}
						}
					} else {
						v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2880, 8)))
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 4)))
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 460, 4)))
						v55 = F_fn_format(m, v10+int32(528), v51, int32(8951523), int32(8784923), int32(38))
						mBase = m.M
						v56 = m.ExcPending
						if v56 != 0 {
							return int32(0)
						} else {
							v59 = v10 + int32(528)
							v67 = F_fn_format(m, v10+int32(16), v59, int32(8951523), int32(8786350), int32(6))
							mBase = m.M
							v68 = m.ExcPending
							if v68 != 0 {
								return int32(0)
							} else {
								v75 = F_my_redel(m, v59, v67, v47, v48<<(uint(int32(6))%32)&int32(256)|int32(48))
								mBase = m.M
								v76 = m.ExcPending
								if v76 != 0 {
									return int32(0)
								} else {
									if v75 == int32(0) {
										v79 = F_mi_open_datafile(m, l1, v12)
										mBase = m.M
										v80 = m.ExcPending
										if v80 != 0 {
											return int32(0)
										} else {
											v83 = base.B2i32(v79 != int32(0))
											m.G0 = v10 + int32(1040)
											return v83
										}
									} else {
										v83 = int32(1)
										m.G0 = v10 + int32(1040)
										return v83
									}
								}
							}
						}
					}
				}
			}
		} else {
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 468, 4)))
			if v40 != 0 {
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 796, 4)))
				v42 = F___wrap_munmap(m, v40, v41)
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					return int32(0)
				} else {
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 468, 4))) = int32(0)
					v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2880, 8)))
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 4)))
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 460, 4)))
					v55 = F_fn_format(m, v10+int32(528), v51, int32(8951523), int32(8784923), int32(38))
					mBase = m.M
					v56 = m.ExcPending
					if v56 != 0 {
						return int32(0)
					} else {
						v59 = v10 + int32(528)
						v67 = F_fn_format(m, v10+int32(16), v59, int32(8951523), int32(8786350), int32(6))
						mBase = m.M
						v68 = m.ExcPending
						if v68 != 0 {
							return int32(0)
						} else {
							v75 = F_my_redel(m, v59, v67, v47, v48<<(uint(int32(6))%32)&int32(256)|int32(48))
							mBase = m.M
							v76 = m.ExcPending
							if v76 != 0 {
								return int32(0)
							} else {
								if v75 == int32(0) {
									v79 = F_mi_open_datafile(m, l1, v12)
									mBase = m.M
									v80 = m.ExcPending
									if v80 != 0 {
										return int32(0)
									} else {
										v83 = base.B2i32(v79 != int32(0))
										m.G0 = v10 + int32(1040)
										return v83
									}
								} else {
									v83 = int32(1)
									m.G0 = v10 + int32(1040)
									return v83
								}
							}
						}
					}
				}
			} else {
				v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2880, 8)))
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 4)))
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 460, 4)))
				v55 = F_fn_format(m, v10+int32(528), v51, int32(8951523), int32(8784923), int32(38))
				mBase = m.M
				v56 = m.ExcPending
				if v56 != 0 {
					return int32(0)
				} else {
					v59 = v10 + int32(528)
					v67 = F_fn_format(m, v10+int32(16), v59, int32(8951523), int32(8786350), int32(6))
					mBase = m.M
					v68 = m.ExcPending
					if v68 != 0 {
						return int32(0)
					} else {
						v75 = F_my_redel(m, v59, v67, v47, v48<<(uint(int32(6))%32)&int32(256)|int32(48))
						mBase = m.M
						v76 = m.ExcPending
						if v76 != 0 {
							return int32(0)
						} else {
							if v75 == int32(0) {
								v79 = F_mi_open_datafile(m, l1, v12)
								mBase = m.M
								v80 = m.ExcPending
								if v80 != 0 {
									return int32(0)
								} else {
									v83 = base.B2i32(v79 != int32(0))
									m.G0 = v10 + int32(1040)
									return v83
								}
							} else {
								v83 = int32(1)
								m.G0 = v10 + int32(1040)
								return v83
							}
						}
					}
				}
			}
		}
	}
}
func F_roundf(m *base.Module, l0 float32) float32 {
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v17 float32
	_ = v17
	var v22 float32
	_ = v22
	var v28 float32
	_ = v28
	var v36 float32
	_ = v36
	var v40 float32
	_ = v40
	var v43 float32
	_ = v43
	v5 = base.I32_reinterpret_f32(l0)
	v9 = int32(base.Ui32(v5)>>(uint(int32(23))%32)) & int32(255)
	if base.Ui32(v9) <= base.Ui32(int32(149)) {
		if base.Ui32(v9) <= base.Ui32(int32(125)) {
			return base.F32_mul(l0, float32(0))
		} else {
			v17 = base.F32_abs(l0)
			v22 = base.F32_sub(base.F32_add(base.F32_add(v17, float32(8.388608e+06)), float32(-8.388608e+06)), v17)
			if base.F32_gt(v22, float32(0.5)) != 0 {
				v36 = base.F32_add(base.F32_add(v17, v22), float32(-1))
			} else {
				v28 = base.F32_add(v17, v22)
				if base.F32_le(v22, float32(-0.5)) == int32(0) {
					v36 = v28
				} else {
					v36 = base.F32_add(v28, float32(1))
				}
			}
			if v5 < int32(0) {
				v40 = base.F32_neg(v36)
			} else {
				v40 = v36
			}
			v43 = v40
			return v43
		}
	} else {
		v43 = l0
		return v43
	}
}
func F_rw_pr_unlock(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v44 int32
	_ = v44
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
	if v3 != 0 {
		v4 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))) = uint8(v4)
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
		if v6 != 0 {
			v17 = l0 + int32(24)
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
			if v19 == int32(0) {
				v23 = F___private_cond_signal(m, v17, int32(1))
				mBase = m.M
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
				if v24 != 0 {
					v26 = l0 + int32(32)
					for {
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
						v33 = base.AtomicRmwCmpxchg32(m, v26, int32(0), v29, v29+int32(1))
						if v29 != v33 {
							continue
						} else {
							break
						}
						break
					}
					F___wasilibc_futex_wake_wasix(m, v26, int32(1))
					mBase = m.M
				} else {
				}
			}
		} else {
		}
	} else {
		v7 = F___pthread_mutex_lock(m, l0)
		mBase = m.M
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
		v10 = v8 - int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v10
		if v10 != 0 {
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
			if v12 == int32(0) {
			} else {
				v17 = l0 + int32(24)
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
				if v19 == int32(0) {
					v23 = F___private_cond_signal(m, v17, int32(1))
					mBase = m.M
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
					if v24 != 0 {
						v26 = l0 + int32(32)
						for {
							v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
							v33 = base.AtomicRmwCmpxchg32(m, v26, int32(0), v29, v29+int32(1))
							if v29 != v33 {
								continue
							} else {
								break
							}
							break
						}
						F___wasilibc_futex_wake_wasix(m, v26, int32(1))
						mBase = m.M
					} else {
					}
				}
			}
		}
	}
	v44 = F___pthread_mutex_unlock(m, l0)
	mBase = m.M
	return
}
