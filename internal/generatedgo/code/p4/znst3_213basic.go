package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEE4openEPKcj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if v5 != 0 {
		return int32(0)
	} else {
		switch l2&int32(-3) - int32(1) {
		case 0, 16:
			v29 = int32(8713973)
		default:
			v27 = int32(0)
			v29 = v27
		case 4, 20:
			v29 = int32(8708600)
		case 7:
			v29 = int32(8537387)
		case 8, 24:
			v29 = int32(8863035)
		case 11:
			v29 = int32(8707508)
		case 12, 28:
			v29 = int32(8708650)
		case 15, 47:
			v27 = int32(8423237)
			v29 = v27
		case 19, 51:
			v29 = int32(8707411)
		case 23:
			v29 = int32(8863032)
		case 27:
			v29 = int32(8708646)
		case 55:
			v29 = int32(8863029)
		case 59:
			v29 = int32(8708642)
		case 79, 111:
			v29 = int32(8418743)
		case 83, 115:
			v29 = int32(8421286)
		case 119:
			v29 = int32(8421878)
		case 123:
			v29 = int32(8421290)
		}
		if v29 == int32(0) {
			return int32(0)
		} else {
			v32 = F_fopen(m, l1, v29)
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v32
				if v32 == int32(0) {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = l2
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
					if v40 == int32(34) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 76, 4))) = int32(-1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 44, 4))) = int32(0)
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v47 | int32(64)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = int32(0)
					} else {
					}
					if l2&int32(2) == int32(0) {
						return l0
					} else {
						v58 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v58
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
						v63 = F_fseek(m, v60, v58, int32(2))
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							return int32(0)
						} else {
							if v63 == int32(0) {
								return l0
							} else {
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
								v69 = F_fclose(m, v68)
								mBase = m.M
								v70 = m.ExcPending
								if v70 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(0)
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
func F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEE9pbackfailEi(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	v2 = l1
	v5 = int32(-1)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if v6 == int32(0) {
		v34 = v5
		return v34
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if base.Ui32(v9) <= base.Ui32(v10) {
			v34 = v5
			return v34
		} else {
			if v2 == int32(-1) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v9 - int32(1)
				return int32(0)
			} else {
				v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 1))))
				if v19&int32(16) == int32(0) {
					v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9-int32(1))), 0, 1))))
					if v26 != v2&int32(255) {
						v34 = v5
					} else {
						v31 = v9 - int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v31
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v2)
						v34 = v2
					}
				} else {
					v31 = v9 - int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v31
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v2)
					v34 = v2
				}
				return v34
			}
		}
	}
}
func F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE3getEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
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
	var v36 int64
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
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
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int64
	_ = v61
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	v14 = F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE6sentryC2ERS3_b(m, v7+int32(15), l0, int32(1))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))))
		if v19 == int32(1) {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22-int32(12))), 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v25)), 24, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4)))
			if v28 == v29 {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 40, 4)))
				v33 = m.T0[v32].(func(*base.Module, int32) int32)(m, v27)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					v35 = int32(m.ExcTag)
					v36 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v35 == int32(1) {
						m.G0 = v7
						v42 = F___cxa_begin_catch(m, int32(v36))
						mBase = m.M
						v43 = m.ExcPending
						if v43 != 0 {
							return int32(0)
						} else {
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v46 = v44 - int32(12)
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
							v48 = l0 + v47
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 16, 4)))
							v50 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 16, 4))) = v49 | v50
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
							v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v53)), 20, 1))))
							if v55&v50 != 0 {
								F___cxa_rethrow(m)
								mBase = m.M
								v59 = m.ExcPending
								if v59 != 0 {
									v60 = int32(m.ExcTag)
									v61 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v7
									F___cxa_end_catch(m)
									mBase = m.M
									v65 = m.ExcPending
									if v65 != 0 {
										m.ExcPending = 0
										m.G0 = v7
										F__ZSt9terminatev(m)
										mBase = m.M
										v71 = m.ExcPending
										if v71 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v60)
											m.ExcVals[0] = uint64(v61)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v74 = m.ExcPending
								if v74 != 0 {
									return int32(0)
								} else {
									v90 = int32(-1)
									v92 = int32(0)
									v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93-int32(12))), 0, 4)))
									v97 = l0 + v96
									v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 16, 4)))
									F__ZNSt3__28ios_base5clearEj(m, v97, v98|v92)
									mBase = m.M
									v101 = m.ExcPending
									if v101 != 0 {
										return int32(0)
									} else {
										v103 = v90
										m.G0 = v7 + int32(16)
										return v103
									}
								}
							}
						}
					} else {
						m.ExcPending = 1
						return int32(0)
					}
				} else {
					if v33 != int32(-1) {
						v86 = v33
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(1)
						v90 = v86
						v92 = int32(0)
					} else {
						v90 = int32(-1)
						v92 = int32(6)
					}
					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93-int32(12))), 0, 4)))
					v97 = l0 + v96
					v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 16, 4)))
					F__ZNSt3__28ios_base5clearEj(m, v97, v98|v92)
					mBase = m.M
					v101 = m.ExcPending
					if v101 != 0 {
						return int32(0)
					} else {
						v103 = v90
						m.G0 = v7 + int32(16)
						return v103
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4))) = v28 + int32(1)
				v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
				v86 = v81
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(1)
				v90 = v86
				v92 = int32(0)
				v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93-int32(12))), 0, 4)))
				v97 = l0 + v96
				v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 16, 4)))
				F__ZNSt3__28ios_base5clearEj(m, v97, v98|v92)
				mBase = m.M
				v101 = m.ExcPending
				if v101 != 0 {
					return int32(0)
				} else {
					v103 = v90
					m.G0 = v7 + int32(16)
					return v103
				}
			}
		} else {
			v103 = int32(-1)
			m.G0 = v7 + int32(16)
			return v103
		}
	}
}
func F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE8readsomeEPcl(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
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
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int64
	_ = v84
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	v17 = F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE6sentryC2ERS3_b(m, v10+int32(15), l0, int32(1))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 15, 1))))
		if v22 != int32(1) {
			v107 = int32(4)
			v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110-int32(12))), 0, 4)))
			v114 = l0 + v113
			v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 16, 4)))
			F__ZNSt3__28ios_base5clearEj(m, v114, v115|v107)
			mBase = m.M
			v118 = m.ExcPending
			if v118 != 0 {
				return int32(0)
			} else {
				v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				m.G0 = v10 + int32(16)
				return v119
			}
		} else {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25-int32(12))), 0, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v28)), 24, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 4)))
			if base.Ui32(v31) < base.Ui32(v32) {
				v39 = v32 - v31
				switch v39 + int32(1) {
				case 0:
					v107 = int32(2)
					v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110-int32(12))), 0, 4)))
					v114 = l0 + v113
					v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 16, 4)))
					F__ZNSt3__28ios_base5clearEj(m, v114, v115|v107)
					mBase = m.M
					v118 = m.ExcPending
					if v118 != 0 {
						return int32(0)
					} else {
						v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						m.G0 = v10 + int32(16)
						return v119
					}
				case 1:
					v107 = v39
					v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110-int32(12))), 0, 4)))
					v114 = l0 + v113
					v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 16, 4)))
					F__ZNSt3__28ios_base5clearEj(m, v114, v115|v107)
					mBase = m.M
					v118 = m.ExcPending
					if v118 != 0 {
						return int32(0)
					} else {
						v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						m.G0 = v10 + int32(16)
						return v119
					}
				default:
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42-int32(12))), 0, 4)))
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v45)), 24, 4)))
					if l2 < v39 {
						v49 = l2
					} else {
						v49 = v39
					}
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 32, 4)))
					v52 = m.T0[v51].(func(*base.Module, int32, int32, int32) int32)(m, v47, l1, v49)
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						v57 = int32(m.ExcTag)
						v58 = int64(m.ExcVals[0])
						m.ExcPending = 0
						if v57 == int32(1) {
							m.G0 = v10
							v64 = F___cxa_begin_catch(m, int32(v58))
							mBase = m.M
							v65 = m.ExcPending
							if v65 != 0 {
								return int32(0)
							} else {
								v66 = int32(1)
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v69 = v67 - int32(12)
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
								v71 = l0 + v70
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16, 4))) = v72 | v66
								v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
								v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v76)), 20, 1))))
								if v78&v66 != 0 {
									F___cxa_rethrow(m)
									mBase = m.M
									v82 = m.ExcPending
									if v82 != 0 {
										v83 = int32(m.ExcTag)
										v84 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										F___cxa_end_catch(m)
										mBase = m.M
										v88 = m.ExcPending
										if v88 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v94 = m.ExcPending
											if v94 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v83)
												m.ExcVals[0] = uint64(v84)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									F___cxa_end_catch(m)
									mBase = m.M
									v97 = m.ExcPending
									if v97 != 0 {
										return int32(0)
									} else {
										v107 = v66
										v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110-int32(12))), 0, 4)))
										v114 = l0 + v113
										v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 16, 4)))
										F__ZNSt3__28ios_base5clearEj(m, v114, v115|v107)
										mBase = m.M
										v118 = m.ExcPending
										if v118 != 0 {
											return int32(0)
										} else {
											v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											m.G0 = v10 + int32(16)
											return v119
										}
									}
								}
							}
						} else {
							m.ExcPending = 1
							return int32(0)
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v52
						if v49 != v52 {
							v104 = int32(6)
						} else {
							v104 = int32(0)
						}
						v107 = v104
						v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110-int32(12))), 0, 4)))
						v114 = l0 + v113
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 16, 4)))
						F__ZNSt3__28ios_base5clearEj(m, v114, v115|v107)
						mBase = m.M
						v118 = m.ExcPending
						if v118 != 0 {
							return int32(0)
						} else {
							v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							m.G0 = v10 + int32(16)
							return v119
						}
					}
				}
			} else {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 28, 4)))
				v37 = m.T0[v36].(func(*base.Module, int32) int32)(m, v30)
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					v57 = int32(m.ExcTag)
					v58 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v57 == int32(1) {
						m.G0 = v10
						v64 = F___cxa_begin_catch(m, int32(v58))
						mBase = m.M
						v65 = m.ExcPending
						if v65 != 0 {
							return int32(0)
						} else {
							v66 = int32(1)
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v69 = v67 - int32(12)
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
							v71 = l0 + v70
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16, 4))) = v72 | v66
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
							v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v76)), 20, 1))))
							if v78&v66 != 0 {
								F___cxa_rethrow(m)
								mBase = m.M
								v82 = m.ExcPending
								if v82 != 0 {
									v83 = int32(m.ExcTag)
									v84 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									F___cxa_end_catch(m)
									mBase = m.M
									v88 = m.ExcPending
									if v88 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v94 = m.ExcPending
										if v94 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v83)
											m.ExcVals[0] = uint64(v84)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v97 = m.ExcPending
								if v97 != 0 {
									return int32(0)
								} else {
									v107 = v66
									v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110-int32(12))), 0, 4)))
									v114 = l0 + v113
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 16, 4)))
									F__ZNSt3__28ios_base5clearEj(m, v114, v115|v107)
									mBase = m.M
									v118 = m.ExcPending
									if v118 != 0 {
										return int32(0)
									} else {
										v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										m.G0 = v10 + int32(16)
										return v119
									}
								}
							}
						}
					} else {
						m.ExcPending = 1
						return int32(0)
					}
				} else {
					v39 = v37
					switch v39 + int32(1) {
					case 0:
						v107 = int32(2)
						v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110-int32(12))), 0, 4)))
						v114 = l0 + v113
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 16, 4)))
						F__ZNSt3__28ios_base5clearEj(m, v114, v115|v107)
						mBase = m.M
						v118 = m.ExcPending
						if v118 != 0 {
							return int32(0)
						} else {
							v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							m.G0 = v10 + int32(16)
							return v119
						}
					case 1:
						v107 = v39
						v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110-int32(12))), 0, 4)))
						v114 = l0 + v113
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 16, 4)))
						F__ZNSt3__28ios_base5clearEj(m, v114, v115|v107)
						mBase = m.M
						v118 = m.ExcPending
						if v118 != 0 {
							return int32(0)
						} else {
							v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							m.G0 = v10 + int32(16)
							return v119
						}
					default:
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42-int32(12))), 0, 4)))
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v45)), 24, 4)))
						if l2 < v39 {
							v49 = l2
						} else {
							v49 = v39
						}
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 32, 4)))
						v52 = m.T0[v51].(func(*base.Module, int32, int32, int32) int32)(m, v47, l1, v49)
						mBase = m.M
						v53 = m.ExcPending
						if v53 != 0 {
							v57 = int32(m.ExcTag)
							v58 = int64(m.ExcVals[0])
							m.ExcPending = 0
							if v57 == int32(1) {
								m.G0 = v10
								v64 = F___cxa_begin_catch(m, int32(v58))
								mBase = m.M
								v65 = m.ExcPending
								if v65 != 0 {
									return int32(0)
								} else {
									v66 = int32(1)
									v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v69 = v67 - int32(12)
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
									v71 = l0 + v70
									v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16, 4))) = v72 | v66
									v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
									v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v76)), 20, 1))))
									if v78&v66 != 0 {
										F___cxa_rethrow(m)
										mBase = m.M
										v82 = m.ExcPending
										if v82 != 0 {
											v83 = int32(m.ExcTag)
											v84 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											F___cxa_end_catch(m)
											mBase = m.M
											v88 = m.ExcPending
											if v88 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v94 = m.ExcPending
												if v94 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v83)
													m.ExcVals[0] = uint64(v84)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										F___cxa_end_catch(m)
										mBase = m.M
										v97 = m.ExcPending
										if v97 != 0 {
											return int32(0)
										} else {
											v107 = v66
											v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110-int32(12))), 0, 4)))
											v114 = l0 + v113
											v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 16, 4)))
											F__ZNSt3__28ios_base5clearEj(m, v114, v115|v107)
											mBase = m.M
											v118 = m.ExcPending
											if v118 != 0 {
												return int32(0)
											} else {
												v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												m.G0 = v10 + int32(16)
												return v119
											}
										}
									}
								}
							} else {
								m.ExcPending = 1
								return int32(0)
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v52
							if v49 != v52 {
								v104 = int32(6)
							} else {
								v104 = int32(0)
							}
							v107 = v104
							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110-int32(12))), 0, 4)))
							v114 = l0 + v113
							v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 16, 4)))
							F__ZNSt3__28ios_base5clearEj(m, v114, v115|v107)
							mBase = m.M
							v118 = m.ExcPending
							if v118 != 0 {
								return int32(0)
							} else {
								v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								m.G0 = v10 + int32(16)
								return v119
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEED0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int64
	_ = v16
	v4 = F__ZNSt3__28ios_baseD2Ev(m, l0+int32(8))
	mBase = m.M
	v5 = m.ExcPending
	if v5 != 0 {
		return
	} else {
		if l0 == int32(0) {
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v9 == int32(0) {
			} else {
				v13 = F_malloc_usable_size(m, l0)
				mBase = m.M
				v16 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v13))
			}
		}
		F_dlfree(m, l0)
		mBase = m.M
		return
	}
}
func F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEErsERi(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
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
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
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
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int64
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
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
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int64
	_ = v86
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v3
	v15 = F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE6sentryC2ERS3_b(m, v8+int32(11), l0, v3)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 11, 1))))
		if v19 == int32(1) {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22-int32(12))), 0, 4)))
			v29 = F__ZNSt3__26localeC1ERKS0_(m, v8, l0+v25+int32(28))
			mBase = m.M
			v31 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v8, int32(27462200))
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				v50 = int32(m.ExcTag)
				v51 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v54 = F__ZNSt3__26localeD1Ev(m, v8)
				mBase = m.M
				v55 = m.ExcPending
				if v55 != 0 {
				} else {
					{
						m.ExcTag = uint32(v50)
						m.ExcVals[0] = uint64(v51)
						m.ExcPending = 1
					}
				}
				v57 = int32(m.ExcTag)
				v58 = int64(m.ExcVals[0])
				m.ExcPending = 0
				if v57 == int32(1) {
					m.G0 = v8
					v64 = F___cxa_begin_catch(m, int32(v58))
					mBase = m.M
					v65 = m.ExcPending
					if v65 != 0 {
						return int32(0)
					} else {
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						v67 = int32(1)
						v68 = v66 | v67
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v68
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v72 = v70 - int32(12)
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
						v74 = l0 + v73
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 4))) = v75 | v68
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
						v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v78)), 20, 1))))
						if v80&v67 != 0 {
							F___cxa_rethrow(m)
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								v85 = int32(m.ExcTag)
								v86 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								F___cxa_end_catch(m)
								mBase = m.M
								v90 = m.ExcPending
								if v90 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v96 = m.ExcPending
									if v96 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v85)
										m.ExcVals[0] = uint64(v86)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							F___cxa_end_catch(m)
							mBase = m.M
							v99 = m.ExcPending
							if v99 != 0 {
								return int32(0)
							} else {
								v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108-int32(12))), 0, 4)))
								v112 = l0 + v111
								v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 16, 4)))
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
								F__ZNSt3__28ios_base5clearEj(m, v112, v113|v114)
								mBase = m.M
								v117 = m.ExcPending
								if v117 != 0 {
									return int32(0)
								} else {
									m.G0 = v8 + int32(16)
									return l0
								}
							}
						}
					}
				} else {
					m.ExcPending = 1
					return int32(0)
				}
			} else {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v34 = int32(12)
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33-v34)), 0, 4)))
				v37 = l0 + v36
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 4)))
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4)))
				v46 = m.T0[v45].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v31, v38, int32(0), v37, v8+v34, v8+int32(4))
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					v50 = int32(m.ExcTag)
					v51 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v54 = F__ZNSt3__26localeD1Ev(m, v8)
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
					} else {
						{
							m.ExcTag = uint32(v50)
							m.ExcVals[0] = uint64(v51)
							m.ExcPending = 1
						}
					}
					v57 = int32(m.ExcTag)
					v58 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v57 == int32(1) {
						m.G0 = v8
						v64 = F___cxa_begin_catch(m, int32(v58))
						mBase = m.M
						v65 = m.ExcPending
						if v65 != 0 {
							return int32(0)
						} else {
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
							v67 = int32(1)
							v68 = v66 | v67
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v68
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v72 = v70 - int32(12)
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
							v74 = l0 + v73
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 4))) = v75 | v68
							v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
							v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v78)), 20, 1))))
							if v80&v67 != 0 {
								F___cxa_rethrow(m)
								mBase = m.M
								v84 = m.ExcPending
								if v84 != 0 {
									v85 = int32(m.ExcTag)
									v86 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									F___cxa_end_catch(m)
									mBase = m.M
									v90 = m.ExcPending
									if v90 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v96 = m.ExcPending
										if v96 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v85)
											m.ExcVals[0] = uint64(v86)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v99 = m.ExcPending
								if v99 != 0 {
									return int32(0)
								} else {
									v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108-int32(12))), 0, 4)))
									v112 = l0 + v111
									v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 16, 4)))
									v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
									F__ZNSt3__28ios_base5clearEj(m, v112, v113|v114)
									mBase = m.M
									v117 = m.ExcPending
									if v117 != 0 {
										return int32(0)
									} else {
										m.G0 = v8 + int32(16)
										return l0
									}
								}
							}
						}
					} else {
						m.ExcPending = 1
						return int32(0)
					}
				} else {
					v101 = F__ZNSt3__26localeD1Ev(m, v8)
					mBase = m.M
					v102 = m.ExcPending
					if v102 != 0 {
						return int32(0)
					} else {
						v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v103
						v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108-int32(12))), 0, 4)))
						v112 = l0 + v111
						v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 16, 4)))
						v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						F__ZNSt3__28ios_base5clearEj(m, v112, v113|v114)
						mBase = m.M
						v117 = m.ExcPending
						if v117 != 0 {
							return int32(0)
						} else {
							m.G0 = v8 + int32(16)
							return l0
						}
					}
				}
			}
		} else {
			m.G0 = v8 + int32(16)
			return l0
		}
	}
}
func F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE5seekgExNS_8ios_base7seekdirE(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int64
	_ = v45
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
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int64
	_ = v71
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v88 int64
	_ = v88
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11-int32(12))), 0, 4)))
	v15 = l0 + v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
	v18 = v16 & int32(-3)
	F__ZNSt3__28ios_base5clearEj(m, v15, v18)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int32(0)
	} else {
		v26 = F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b(m, v9+int32(31), l0, int32(1))
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 31, 1))))
			if v28 == int32(1) {
				v31 = int32(8)
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33-int32(12))), 0, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v36)), 24, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4)))
				m.T0[v41].(func(*base.Module, int32, int32, int64, int32, int32))(m, v9+v31, v38, l1, l2, v31)
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					v44 = int32(m.ExcTag)
					v45 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v44 == int32(1) {
						m.G0 = v9
						v51 = F___cxa_begin_catch(m, int32(v45))
						mBase = m.M
						v52 = m.ExcPending
						if v52 != 0 {
							return int32(0)
						} else {
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v55 = v53 - int32(12)
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
							v57 = l0 + v56
							v58 = int32(1)
							v59 = v18 | v58
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 16, 4))) = v59 | v60
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
							v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v63)), 20, 1))))
							if v65&v58 != 0 {
								F___cxa_rethrow(m)
								mBase = m.M
								v69 = m.ExcPending
								if v69 != 0 {
									v70 = int32(m.ExcTag)
									v71 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v9
									F___cxa_end_catch(m)
									mBase = m.M
									v75 = m.ExcPending
									if v75 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v81 = m.ExcPending
										if v81 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v70)
											m.ExcVals[0] = uint64(v71)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v84 = m.ExcPending
								if v84 != 0 {
									return int32(0)
								} else {
									v93 = v59
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95-int32(12))), 0, 4)))
									v99 = l0 + v98
									v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 16, 4)))
									F__ZNSt3__28ios_base5clearEj(m, v99, v100|v93)
									mBase = m.M
									v103 = m.ExcPending
									if v103 != 0 {
										return int32(0)
									} else {
										m.G0 = v9 + int32(32)
										return l0
									}
								}
							}
						}
					} else {
						m.ExcPending = 1
						return int32(0)
					}
				} else {
					v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8)))
					if v88 == int64(-1) {
						v91 = v18 | int32(4)
					} else {
						v91 = v18
					}
					v93 = v91
					v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95-int32(12))), 0, 4)))
					v99 = l0 + v98
					v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 16, 4)))
					F__ZNSt3__28ios_base5clearEj(m, v99, v100|v93)
					mBase = m.M
					v103 = m.ExcPending
					if v103 != 0 {
						return int32(0)
					} else {
						m.G0 = v9 + int32(32)
						return l0
					}
				}
			} else {
				m.G0 = v9 + int32(32)
				return l0
			}
		}
	}
}
func F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEErsERb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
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
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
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
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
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
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v3
	v15 = F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b(m, v8+int32(11), l0, v3)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 11, 1))))
		if v19 == int32(1) {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24-int32(12))), 0, 4)))
			v31 = F__ZNSt3__26localeC1ERKS0_(m, v8+int32(4), l0+v27+int32(28))
			mBase = m.M
			v35 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v8+int32(4), int32(27462208))
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				v52 = int32(m.ExcTag)
				v53 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v58 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
				mBase = m.M
				v59 = m.ExcPending
				if v59 != 0 {
				} else {
					{
						m.ExcTag = uint32(v52)
						m.ExcVals[0] = uint64(v53)
						m.ExcPending = 1
					}
				}
				v61 = int32(m.ExcTag)
				v62 = int64(m.ExcVals[0])
				m.ExcPending = 0
				if v61 == int32(1) {
					m.G0 = v8
					v68 = F___cxa_begin_catch(m, int32(v62))
					mBase = m.M
					v69 = m.ExcPending
					if v69 != 0 {
						return int32(0)
					} else {
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						v71 = int32(1)
						v72 = v70 | v71
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v72
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v76 = v74 - int32(12)
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
						v78 = l0 + v77
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4))) = v79 | v72
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
						v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v82)), 20, 1))))
						if v84&v71 != 0 {
							F___cxa_rethrow(m)
							mBase = m.M
							v88 = m.ExcPending
							if v88 != 0 {
								v89 = int32(m.ExcTag)
								v90 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								F___cxa_end_catch(m)
								mBase = m.M
								v94 = m.ExcPending
								if v94 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v100 = m.ExcPending
									if v100 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v89)
										m.ExcVals[0] = uint64(v90)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							F___cxa_end_catch(m)
							mBase = m.M
							v103 = m.ExcPending
							if v103 != 0 {
								return int32(0)
							} else {
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
								v116 = l0 + v115
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
								F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
								mBase = m.M
								v121 = m.ExcPending
								if v121 != 0 {
									return int32(0)
								} else {
									m.G0 = v8 + int32(16)
									return l0
								}
							}
						}
					}
				} else {
					m.ExcPending = 1
					return int32(0)
				}
			} else {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v38 = int32(12)
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37-v38)), 0, 4)))
				v41 = l0 + v40
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4)))
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 4)))
				v48 = m.T0[v47].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v35, v42, int32(0), v41, v8+v38, l1)
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					v52 = int32(m.ExcTag)
					v53 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v58 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
					} else {
						{
							m.ExcTag = uint32(v52)
							m.ExcVals[0] = uint64(v53)
							m.ExcPending = 1
						}
					}
					v61 = int32(m.ExcTag)
					v62 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v61 == int32(1) {
						m.G0 = v8
						v68 = F___cxa_begin_catch(m, int32(v62))
						mBase = m.M
						v69 = m.ExcPending
						if v69 != 0 {
							return int32(0)
						} else {
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
							v71 = int32(1)
							v72 = v70 | v71
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v72
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v76 = v74 - int32(12)
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
							v78 = l0 + v77
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4))) = v79 | v72
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
							v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v82)), 20, 1))))
							if v84&v71 != 0 {
								F___cxa_rethrow(m)
								mBase = m.M
								v88 = m.ExcPending
								if v88 != 0 {
									v89 = int32(m.ExcTag)
									v90 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									F___cxa_end_catch(m)
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v100 = m.ExcPending
										if v100 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v89)
											m.ExcVals[0] = uint64(v90)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v103 = m.ExcPending
								if v103 != 0 {
									return int32(0)
								} else {
									v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
									v116 = l0 + v115
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
									F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
									mBase = m.M
									v121 = m.ExcPending
									if v121 != 0 {
										return int32(0)
									} else {
										m.G0 = v8 + int32(16)
										return l0
									}
								}
							}
						}
					} else {
						m.ExcPending = 1
						return int32(0)
					}
				} else {
					v107 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
					mBase = m.M
					v108 = m.ExcPending
					if v108 != 0 {
						return int32(0)
					} else {
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
						v116 = l0 + v115
						v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
						mBase = m.M
						v121 = m.ExcPending
						if v121 != 0 {
							return int32(0)
						} else {
							m.G0 = v8 + int32(16)
							return l0
						}
					}
				}
			}
		} else {
			m.G0 = v8 + int32(16)
			return l0
		}
	}
}
func F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEErsERy(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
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
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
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
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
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
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v3
	v15 = F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b(m, v8+int32(11), l0, v3)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 11, 1))))
		if v19 == int32(1) {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24-int32(12))), 0, 4)))
			v31 = F__ZNSt3__26localeC1ERKS0_(m, v8+int32(4), l0+v27+int32(28))
			mBase = m.M
			v35 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v8+int32(4), int32(27462208))
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				v52 = int32(m.ExcTag)
				v53 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v58 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
				mBase = m.M
				v59 = m.ExcPending
				if v59 != 0 {
				} else {
					{
						m.ExcTag = uint32(v52)
						m.ExcVals[0] = uint64(v53)
						m.ExcPending = 1
					}
				}
				v61 = int32(m.ExcTag)
				v62 = int64(m.ExcVals[0])
				m.ExcPending = 0
				if v61 == int32(1) {
					m.G0 = v8
					v68 = F___cxa_begin_catch(m, int32(v62))
					mBase = m.M
					v69 = m.ExcPending
					if v69 != 0 {
						return int32(0)
					} else {
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						v71 = int32(1)
						v72 = v70 | v71
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v72
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v76 = v74 - int32(12)
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
						v78 = l0 + v77
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4))) = v79 | v72
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
						v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v82)), 20, 1))))
						if v84&v71 != 0 {
							F___cxa_rethrow(m)
							mBase = m.M
							v88 = m.ExcPending
							if v88 != 0 {
								v89 = int32(m.ExcTag)
								v90 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								F___cxa_end_catch(m)
								mBase = m.M
								v94 = m.ExcPending
								if v94 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v100 = m.ExcPending
									if v100 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v89)
										m.ExcVals[0] = uint64(v90)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							F___cxa_end_catch(m)
							mBase = m.M
							v103 = m.ExcPending
							if v103 != 0 {
								return int32(0)
							} else {
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
								v116 = l0 + v115
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
								F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
								mBase = m.M
								v121 = m.ExcPending
								if v121 != 0 {
									return int32(0)
								} else {
									m.G0 = v8 + int32(16)
									return l0
								}
							}
						}
					}
				} else {
					m.ExcPending = 1
					return int32(0)
				}
			} else {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v38 = int32(12)
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37-v38)), 0, 4)))
				v41 = l0 + v40
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4)))
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 36, 4)))
				v48 = m.T0[v47].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v35, v42, int32(0), v41, v8+v38, l1)
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					v52 = int32(m.ExcTag)
					v53 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v58 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
					} else {
						{
							m.ExcTag = uint32(v52)
							m.ExcVals[0] = uint64(v53)
							m.ExcPending = 1
						}
					}
					v61 = int32(m.ExcTag)
					v62 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v61 == int32(1) {
						m.G0 = v8
						v68 = F___cxa_begin_catch(m, int32(v62))
						mBase = m.M
						v69 = m.ExcPending
						if v69 != 0 {
							return int32(0)
						} else {
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
							v71 = int32(1)
							v72 = v70 | v71
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v72
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v76 = v74 - int32(12)
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
							v78 = l0 + v77
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4))) = v79 | v72
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
							v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v82)), 20, 1))))
							if v84&v71 != 0 {
								F___cxa_rethrow(m)
								mBase = m.M
								v88 = m.ExcPending
								if v88 != 0 {
									v89 = int32(m.ExcTag)
									v90 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									F___cxa_end_catch(m)
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v100 = m.ExcPending
										if v100 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v89)
											m.ExcVals[0] = uint64(v90)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v103 = m.ExcPending
								if v103 != 0 {
									return int32(0)
								} else {
									v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
									v116 = l0 + v115
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
									F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
									mBase = m.M
									v121 = m.ExcPending
									if v121 != 0 {
										return int32(0)
									} else {
										m.G0 = v8 + int32(16)
										return l0
									}
								}
							}
						}
					} else {
						m.ExcPending = 1
						return int32(0)
					}
				} else {
					v107 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
					mBase = m.M
					v108 = m.ExcPending
					if v108 != 0 {
						return int32(0)
					} else {
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
						v116 = l0 + v115
						v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
						mBase = m.M
						v121 = m.ExcPending
						if v121 != 0 {
							return int32(0)
						} else {
							m.G0 = v8 + int32(16)
							return l0
						}
					}
				}
			}
		} else {
			m.G0 = v8 + int32(16)
			return l0
		}
	}
}
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEElsEPKv(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IPKvEERS3_T_(m, l0, l1)
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		return v3
	}
}
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEElsEb(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IbEERS3_T_(m, l0, l1)
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		return v3
	}
}
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEElsEi(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100IiEERS3_T_(m, l0, l1)
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		return v3
	}
}
func F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE25__put_num_integer_promoteB8ne200100ItEERS3_T_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int64
	_ = v74
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v109 int64
	_ = v109
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v122 int64
	_ = v122
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int64
	_ = v140
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v14 = F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE6sentryC1ERS3_(m, v10+int32(4), l0)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		v121 = int32(m.ExcTag)
		v122 = int64(m.ExcVals[0])
		m.ExcPending = 0
		if v121 == int32(1) {
			m.G0 = v10
			v128 = F___cxa_begin_catch(m, int32(v122))
			mBase = m.M
			v131 = m.ExcPending
			if v131 != 0 {
				return int32(0)
			} else {
				v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
				F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
				mBase = m.M
				v138 = m.ExcPending
				if v138 != 0 {
					v139 = int32(m.ExcTag)
					v140 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					F___cxa_end_catch(m)
					mBase = m.M
					v144 = m.ExcPending
					if v144 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v150 = m.ExcPending
						if v150 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v139)
							m.ExcVals[0] = uint64(v140)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					F___cxa_end_catch(m)
					mBase = m.M
					v153 = m.ExcPending
					if v153 != 0 {
						return int32(0)
					} else {
						m.G0 = v10 + int32(16)
						return l0
					}
				}
			}
		} else {
			m.ExcPending = 1
			return int32(0)
		}
	} else {
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 1))))
		if v16 != int32(1) {
			v161 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
			mBase = m.M
			v162 = m.ExcPending
			if v162 != 0 {
				return int32(0)
			} else {
				m.G0 = v10 + int32(16)
				return l0
			}
		} else {
			v19 = int32(12)
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21-v19)), 0, 4)))
			v28 = F__ZNSt3__26localeC1ERKS0_(m, v10+v19, l0+v24+int32(28))
			mBase = m.M
			v32 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v10+int32(12), int32(27462224))
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				v34 = int32(m.ExcTag)
				v35 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v40 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
				} else {
					{
						m.ExcTag = uint32(v34)
						m.ExcVals[0] = uint64(v35)
						m.ExcPending = 1
					}
				}
				v108 = int32(m.ExcTag)
				v109 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v114 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
				mBase = m.M
				v115 = m.ExcPending
				if v115 != 0 {
				} else {
					{
						m.ExcTag = uint32(v108)
						m.ExcVals[0] = uint64(v109)
						m.ExcPending = 1
					}
				}
				v121 = int32(m.ExcTag)
				v122 = int64(m.ExcVals[0])
				m.ExcPending = 0
				if v121 == int32(1) {
					m.G0 = v10
					v128 = F___cxa_begin_catch(m, int32(v122))
					mBase = m.M
					v131 = m.ExcPending
					if v131 != 0 {
						return int32(0)
					} else {
						v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
						F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
						mBase = m.M
						v138 = m.ExcPending
						if v138 != 0 {
							v139 = int32(m.ExcTag)
							v140 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							F___cxa_end_catch(m)
							mBase = m.M
							v144 = m.ExcPending
							if v144 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v150 = m.ExcPending
								if v150 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v139)
									m.ExcVals[0] = uint64(v140)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							F___cxa_end_catch(m)
							mBase = m.M
							v153 = m.ExcPending
							if v153 != 0 {
								return int32(0)
							} else {
								m.G0 = v10 + int32(16)
								return l0
							}
						}
					}
				} else {
					m.ExcPending = 1
					return int32(0)
				}
			} else {
				v45 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
				mBase = m.M
				v46 = m.ExcPending
				if v46 != 0 {
					v108 = int32(m.ExcTag)
					v109 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v114 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
					mBase = m.M
					v115 = m.ExcPending
					if v115 != 0 {
					} else {
						{
							m.ExcTag = uint32(v108)
							m.ExcVals[0] = uint64(v109)
							m.ExcPending = 1
						}
					}
					v121 = int32(m.ExcTag)
					v122 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v121 == int32(1) {
						m.G0 = v10
						v128 = F___cxa_begin_catch(m, int32(v122))
						mBase = m.M
						v131 = m.ExcPending
						if v131 != 0 {
							return int32(0)
						} else {
							v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
							F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
							mBase = m.M
							v138 = m.ExcPending
							if v138 != 0 {
								v139 = int32(m.ExcTag)
								v140 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								F___cxa_end_catch(m)
								mBase = m.M
								v144 = m.ExcPending
								if v144 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v150 = m.ExcPending
									if v150 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v139)
										m.ExcVals[0] = uint64(v140)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v153 = m.ExcPending
								if v153 != 0 {
									return int32(0)
								} else {
									m.G0 = v10 + int32(16)
									return l0
								}
							}
						}
					} else {
						m.ExcPending = 1
						return int32(0)
					}
				} else {
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47-int32(12))), 0, 4)))
					v51 = l0 + v50
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 24, 4)))
					v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 80, 1))))
					if v53 == int32(1) {
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 76, 4)))
						v89 = v56
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 24, 4)))
						v92 = m.T0[v91].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v32, v52, v51, v89, l1)
						mBase = m.M
						v93 = m.ExcPending
						if v93 != 0 {
							v108 = int32(m.ExcTag)
							v109 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v114 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
							mBase = m.M
							v115 = m.ExcPending
							if v115 != 0 {
							} else {
								{
									m.ExcTag = uint32(v108)
									m.ExcVals[0] = uint64(v109)
									m.ExcPending = 1
								}
							}
							v121 = int32(m.ExcTag)
							v122 = int64(m.ExcVals[0])
							m.ExcPending = 0
							if v121 == int32(1) {
								m.G0 = v10
								v128 = F___cxa_begin_catch(m, int32(v122))
								mBase = m.M
								v131 = m.ExcPending
								if v131 != 0 {
									return int32(0)
								} else {
									v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
									F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
									mBase = m.M
									v138 = m.ExcPending
									if v138 != 0 {
										v139 = int32(m.ExcTag)
										v140 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										F___cxa_end_catch(m)
										mBase = m.M
										v144 = m.ExcPending
										if v144 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v150 = m.ExcPending
											if v150 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v139)
												m.ExcVals[0] = uint64(v140)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										F___cxa_end_catch(m)
										mBase = m.M
										v153 = m.ExcPending
										if v153 != 0 {
											return int32(0)
										} else {
											m.G0 = v10 + int32(16)
											return l0
										}
									}
								}
							} else {
								m.ExcPending = 1
								return int32(0)
							}
						} else {
							if v92 != 0 {
								v161 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
								mBase = m.M
								v162 = m.ExcPending
								if v162 != 0 {
									return int32(0)
								} else {
									m.G0 = v10 + int32(16)
									return l0
								}
							} else {
								v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94-int32(12))), 0, 4)))
								v98 = l0 + v97
								v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 16, 4)))
								F__ZNSt3__28ios_base5clearEj(m, v98, v99|int32(5))
								mBase = m.M
								v103 = m.ExcPending
								if v103 != 0 {
									v108 = int32(m.ExcTag)
									v109 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v114 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
									mBase = m.M
									v115 = m.ExcPending
									if v115 != 0 {
									} else {
										{
											m.ExcTag = uint32(v108)
											m.ExcVals[0] = uint64(v109)
											m.ExcPending = 1
										}
									}
									v121 = int32(m.ExcTag)
									v122 = int64(m.ExcVals[0])
									m.ExcPending = 0
									if v121 == int32(1) {
										m.G0 = v10
										v128 = F___cxa_begin_catch(m, int32(v122))
										mBase = m.M
										v131 = m.ExcPending
										if v131 != 0 {
											return int32(0)
										} else {
											v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
											F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
											mBase = m.M
											v138 = m.ExcPending
											if v138 != 0 {
												v139 = int32(m.ExcTag)
												v140 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												F___cxa_end_catch(m)
												mBase = m.M
												v144 = m.ExcPending
												if v144 != 0 {
													m.ExcPending = 0
													m.G0 = v10
													F__ZSt9terminatev(m)
													mBase = m.M
													v150 = m.ExcPending
													if v150 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v139)
														m.ExcVals[0] = uint64(v140)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												F___cxa_end_catch(m)
												mBase = m.M
												v153 = m.ExcPending
												if v153 != 0 {
													return int32(0)
												} else {
													m.G0 = v10 + int32(16)
													return l0
												}
											}
										}
									} else {
										m.ExcPending = 1
										return int32(0)
									}
								} else {
									v161 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
									mBase = m.M
									v162 = m.ExcPending
									if v162 != 0 {
										return int32(0)
									} else {
										m.G0 = v10 + int32(16)
										return l0
									}
								}
							}
						}
					} else {
						v61 = F__ZNSt3__26localeC1ERKS0_(m, v10+int32(12), v51+int32(28))
						mBase = m.M
						v65 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v10+int32(12), int32(27462528))
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
							v73 = int32(m.ExcTag)
							v74 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v79 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
							mBase = m.M
							v80 = m.ExcPending
							if v80 != 0 {
							} else {
								{
									m.ExcTag = uint32(v73)
									m.ExcVals[0] = uint64(v74)
									m.ExcPending = 1
								}
							}
							v108 = int32(m.ExcTag)
							v109 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v114 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
							mBase = m.M
							v115 = m.ExcPending
							if v115 != 0 {
							} else {
								{
									m.ExcTag = uint32(v108)
									m.ExcVals[0] = uint64(v109)
									m.ExcPending = 1
								}
							}
							v121 = int32(m.ExcTag)
							v122 = int64(m.ExcVals[0])
							m.ExcPending = 0
							if v121 == int32(1) {
								m.G0 = v10
								v128 = F___cxa_begin_catch(m, int32(v122))
								mBase = m.M
								v131 = m.ExcPending
								if v131 != 0 {
									return int32(0)
								} else {
									v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
									F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
									mBase = m.M
									v138 = m.ExcPending
									if v138 != 0 {
										v139 = int32(m.ExcTag)
										v140 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										F___cxa_end_catch(m)
										mBase = m.M
										v144 = m.ExcPending
										if v144 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v150 = m.ExcPending
											if v150 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v139)
												m.ExcVals[0] = uint64(v140)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										F___cxa_end_catch(m)
										mBase = m.M
										v153 = m.ExcPending
										if v153 != 0 {
											return int32(0)
										} else {
											m.G0 = v10 + int32(16)
											return l0
										}
									}
								}
							} else {
								m.ExcPending = 1
								return int32(0)
							}
						} else {
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 44, 4)))
							v70 = m.T0[v69].(func(*base.Module, int32, int32) int32)(m, v65, int32(32))
							mBase = m.M
							v71 = m.ExcPending
							if v71 != 0 {
								v73 = int32(m.ExcTag)
								v74 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v79 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
								mBase = m.M
								v80 = m.ExcPending
								if v80 != 0 {
								} else {
									{
										m.ExcTag = uint32(v73)
										m.ExcVals[0] = uint64(v74)
										m.ExcPending = 1
									}
								}
								v108 = int32(m.ExcTag)
								v109 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v114 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
								mBase = m.M
								v115 = m.ExcPending
								if v115 != 0 {
								} else {
									{
										m.ExcTag = uint32(v108)
										m.ExcVals[0] = uint64(v109)
										m.ExcPending = 1
									}
								}
								v121 = int32(m.ExcTag)
								v122 = int64(m.ExcVals[0])
								m.ExcPending = 0
								if v121 == int32(1) {
									m.G0 = v10
									v128 = F___cxa_begin_catch(m, int32(v122))
									mBase = m.M
									v131 = m.ExcPending
									if v131 != 0 {
										return int32(0)
									} else {
										v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
										F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
										mBase = m.M
										v138 = m.ExcPending
										if v138 != 0 {
											v139 = int32(m.ExcTag)
											v140 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											F___cxa_end_catch(m)
											mBase = m.M
											v144 = m.ExcPending
											if v144 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v150 = m.ExcPending
												if v150 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v139)
													m.ExcVals[0] = uint64(v140)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											F___cxa_end_catch(m)
											mBase = m.M
											v153 = m.ExcPending
											if v153 != 0 {
												return int32(0)
											} else {
												m.G0 = v10 + int32(16)
												return l0
											}
										}
									}
								} else {
									m.ExcPending = 1
									return int32(0)
								}
							} else {
								v84 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
								mBase = m.M
								v85 = m.ExcPending
								if v85 != 0 {
									v108 = int32(m.ExcTag)
									v109 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v114 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
									mBase = m.M
									v115 = m.ExcPending
									if v115 != 0 {
									} else {
										{
											m.ExcTag = uint32(v108)
											m.ExcVals[0] = uint64(v109)
											m.ExcPending = 1
										}
									}
									v121 = int32(m.ExcTag)
									v122 = int64(m.ExcVals[0])
									m.ExcPending = 0
									if v121 == int32(1) {
										m.G0 = v10
										v128 = F___cxa_begin_catch(m, int32(v122))
										mBase = m.M
										v131 = m.ExcPending
										if v131 != 0 {
											return int32(0)
										} else {
											v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
											F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
											mBase = m.M
											v138 = m.ExcPending
											if v138 != 0 {
												v139 = int32(m.ExcTag)
												v140 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												F___cxa_end_catch(m)
												mBase = m.M
												v144 = m.ExcPending
												if v144 != 0 {
													m.ExcPending = 0
													m.G0 = v10
													F__ZSt9terminatev(m)
													mBase = m.M
													v150 = m.ExcPending
													if v150 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v139)
														m.ExcVals[0] = uint64(v140)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												F___cxa_end_catch(m)
												mBase = m.M
												v153 = m.ExcPending
												if v153 != 0 {
													return int32(0)
												} else {
													m.G0 = v10 + int32(16)
													return l0
												}
											}
										}
									} else {
										m.ExcPending = 1
										return int32(0)
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 76, 4))) = v70
									v87 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 80, 1))) = uint8(v87)
									v89 = v70
									v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
									v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 24, 4)))
									v92 = m.T0[v91].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v32, v52, v51, v89, l1)
									mBase = m.M
									v93 = m.ExcPending
									if v93 != 0 {
										v108 = int32(m.ExcTag)
										v109 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v114 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
										mBase = m.M
										v115 = m.ExcPending
										if v115 != 0 {
										} else {
											{
												m.ExcTag = uint32(v108)
												m.ExcVals[0] = uint64(v109)
												m.ExcPending = 1
											}
										}
										v121 = int32(m.ExcTag)
										v122 = int64(m.ExcVals[0])
										m.ExcPending = 0
										if v121 == int32(1) {
											m.G0 = v10
											v128 = F___cxa_begin_catch(m, int32(v122))
											mBase = m.M
											v131 = m.ExcPending
											if v131 != 0 {
												return int32(0)
											} else {
												v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
												F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
												mBase = m.M
												v138 = m.ExcPending
												if v138 != 0 {
													v139 = int32(m.ExcTag)
													v140 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													F___cxa_end_catch(m)
													mBase = m.M
													v144 = m.ExcPending
													if v144 != 0 {
														m.ExcPending = 0
														m.G0 = v10
														F__ZSt9terminatev(m)
														mBase = m.M
														v150 = m.ExcPending
														if v150 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														{
															m.ExcTag = uint32(v139)
															m.ExcVals[0] = uint64(v140)
															m.ExcPending = 1
														}
														return int32(0)
													}
												} else {
													F___cxa_end_catch(m)
													mBase = m.M
													v153 = m.ExcPending
													if v153 != 0 {
														return int32(0)
													} else {
														m.G0 = v10 + int32(16)
														return l0
													}
												}
											}
										} else {
											m.ExcPending = 1
											return int32(0)
										}
									} else {
										if v92 != 0 {
											v161 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
											mBase = m.M
											v162 = m.ExcPending
											if v162 != 0 {
												return int32(0)
											} else {
												m.G0 = v10 + int32(16)
												return l0
											}
										} else {
											v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94-int32(12))), 0, 4)))
											v98 = l0 + v97
											v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 16, 4)))
											F__ZNSt3__28ios_base5clearEj(m, v98, v99|int32(5))
											mBase = m.M
											v103 = m.ExcPending
											if v103 != 0 {
												v108 = int32(m.ExcTag)
												v109 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v114 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
												mBase = m.M
												v115 = m.ExcPending
												if v115 != 0 {
												} else {
													{
														m.ExcTag = uint32(v108)
														m.ExcVals[0] = uint64(v109)
														m.ExcPending = 1
													}
												}
												v121 = int32(m.ExcTag)
												v122 = int64(m.ExcVals[0])
												m.ExcPending = 0
												if v121 == int32(1) {
													m.G0 = v10
													v128 = F___cxa_begin_catch(m, int32(v122))
													mBase = m.M
													v131 = m.ExcPending
													if v131 != 0 {
														return int32(0)
													} else {
														v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
														F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
														mBase = m.M
														v138 = m.ExcPending
														if v138 != 0 {
															v139 = int32(m.ExcTag)
															v140 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v10
															F___cxa_end_catch(m)
															mBase = m.M
															v144 = m.ExcPending
															if v144 != 0 {
																m.ExcPending = 0
																m.G0 = v10
																F__ZSt9terminatev(m)
																mBase = m.M
																v150 = m.ExcPending
																if v150 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																{
																	m.ExcTag = uint32(v139)
																	m.ExcVals[0] = uint64(v140)
																	m.ExcPending = 1
																}
																return int32(0)
															}
														} else {
															F___cxa_end_catch(m)
															mBase = m.M
															v153 = m.ExcPending
															if v153 != 0 {
																return int32(0)
															} else {
																m.G0 = v10 + int32(16)
																return l0
															}
														}
													}
												} else {
													m.ExcPending = 1
													return int32(0)
												}
											} else {
												v161 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
												mBase = m.M
												v162 = m.ExcPending
												if v162 != 0 {
													return int32(0)
												} else {
													m.G0 = v10 + int32(16)
													return l0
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
func F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEElsEd(m *base.Module, l0 int32, l1 float64) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE9__put_numB8ne200100IdEERS3_T_(m, l0, l1)
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		return v3
	}
}
