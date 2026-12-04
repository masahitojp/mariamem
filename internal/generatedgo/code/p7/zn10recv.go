package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN10recv_sys_t10parse_mmapILNS_5storeE0ELj4036990877EEENS_16parse_mtr_resultEb(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int64
	_ = v105
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	v10 = m.G0
	v11 = int32(16)
	v12 = v10 - v11
	m.G0 = v12
	v14 = m.G0
	v16 = v14 - v11
	m.G0 = v16
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746304, 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739364, 0, 4)))
	v22 = v19 + v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v22
	v27 = F__ZL15log_parse_startI8recv_bufEN10recv_sys_t16parse_mtr_resultERT_j(m, v16+int32(12), int32(8))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		return int32(0)
	} else {
		if v27 == int32(0) {
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746304, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739368, 0, 4))) = v22 - v35
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739364, 0, 4))) = v39 - v35 + int32(13)
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739432, 0, 4)))
			v46 = v39 - v22
			v48 = v46 + int32(9)
			if v48 != 0 {
				base.MemoryCopy(m, v45, v22, v48)
			} else {
			}
			F__Z15log_decrypt_mtrPhPKh(m, v45, v45+v46)
			mBase = m.M
			v52 = m.ExcPending
			if v52 != 0 {
				return int32(0)
			} else {
				v55 = F__ZN10recv_sys_t10parse_tailILb0ELNS_5storeE0EEENS_16parse_mtr_resultEPKhbm(m, v45, l0, v46+int32(13))
				mBase = m.M
				v56 = m.ExcPending
				if v56 != 0 {
					return int32(0)
				} else {
					v57 = v55
					m.G0 = v16 + int32(16)
					if v57 != int32(1) {
						v153 = v57
						m.G0 = v12 + int32(16)
						return v153
					} else {
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746328, 0, 4)))
						if v67 != 0 {
							v153 = int32(1)
							m.G0 = v12 + int32(16)
							return v153
						} else {
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746304, 0, 4)))
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739364, 0, 4)))
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739360, 0, 4)))
							if v72 == v74 {
								v76 = int32(12288)
							} else {
								v76 = v72
							}
							v77 = v69 + v76
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v77
							v82 = F__ZL15log_parse_startI9recv_ringEN10recv_sys_t16parse_mtr_resultERT_j(m, v12+int32(12), int32(8))
							mBase = m.M
							v83 = m.ExcPending
							if v83 != 0 {
								return int32(0)
							} else {
								if v82 != 0 {
									v153 = v82
									m.G0 = v12 + int32(16)
									return v153
								} else {
									v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746304, 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739368, 0, 4))) = v77 - v86
									v90 = int32(12288)
									v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
									v93 = v91 + int32(13)
									v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739360, 0, 4)))
									v97 = v90 - v96
									v99 = v86 + v96
									if base.Ui32(v99) <= base.Ui32(v93) {
										v101 = v97
									} else {
										v101 = int32(0)
									}
									v103 = v93 + v101 - v86
									v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746208, 0, 8)))
									if v105 == base.I64_extend_i32_u(v103) {
										v108 = v90
									} else {
										v108 = v103
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739364, 0, 4))) = v108
									v112 = v91 - v77
									v116 = (v96-int32(12288))&(v112>>(uint(int32(31))%32)) + v112
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739432, 0, 4)))
									v120 = v91 + int32(8)
									if base.Ui32(v99) <= base.Ui32(v120) {
										v123 = v97
									} else {
										v123 = int32(0)
									}
									if base.Ui32(v77) <= base.Ui32(v120+v123) {
										v127 = v116 + int32(9)
										if v127 == int32(0) {
										} else {
											base.MemoryCopy(m, v118, v77, v127)
										}
									} else {
										v131 = v99 - v77
										if v131 != 0 {
											base.MemoryCopy(m, v118, v77, v131)
										} else {
										}
										v135 = v116 - v131 + int32(9)
										if v135 == int32(0) {
										} else {
											v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746304, 0, 4)))
											base.MemoryCopy(m, v118+v131, v140+int32(12288), v135)
										}
									}
									F__Z15log_decrypt_mtrPhPKh(m, v118, v118+v116)
									mBase = m.M
									v148 = m.ExcPending
									if v148 != 0 {
										return int32(0)
									} else {
										v151 = F__ZN10recv_sys_t10parse_tailILb0ELNS_5storeE0EEENS_16parse_mtr_resultEPKhbm(m, v118, l0, v116+int32(13))
										mBase = m.M
										v152 = m.ExcPending
										if v152 != 0 {
											return int32(0)
										} else {
											v153 = v151
											m.G0 = v12 + int32(16)
											return v153
										}
									}
								}
							}
						}
					}
				}
			}
		} else {
			v57 = v27
			m.G0 = v16 + int32(16)
			if v57 != int32(1) {
				v153 = v57
				m.G0 = v12 + int32(16)
				return v153
			} else {
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746328, 0, 4)))
				if v67 != 0 {
					v153 = int32(1)
					m.G0 = v12 + int32(16)
					return v153
				} else {
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746304, 0, 4)))
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739364, 0, 4)))
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739360, 0, 4)))
					if v72 == v74 {
						v76 = int32(12288)
					} else {
						v76 = v72
					}
					v77 = v69 + v76
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v77
					v82 = F__ZL15log_parse_startI9recv_ringEN10recv_sys_t16parse_mtr_resultERT_j(m, v12+int32(12), int32(8))
					mBase = m.M
					v83 = m.ExcPending
					if v83 != 0 {
						return int32(0)
					} else {
						if v82 != 0 {
							v153 = v82
							m.G0 = v12 + int32(16)
							return v153
						} else {
							v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746304, 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739368, 0, 4))) = v77 - v86
							v90 = int32(12288)
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
							v93 = v91 + int32(13)
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739360, 0, 4)))
							v97 = v90 - v96
							v99 = v86 + v96
							if base.Ui32(v99) <= base.Ui32(v93) {
								v101 = v97
							} else {
								v101 = int32(0)
							}
							v103 = v93 + v101 - v86
							v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746208, 0, 8)))
							if v105 == base.I64_extend_i32_u(v103) {
								v108 = v90
							} else {
								v108 = v103
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739364, 0, 4))) = v108
							v112 = v91 - v77
							v116 = (v96-int32(12288))&(v112>>(uint(int32(31))%32)) + v112
							v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739432, 0, 4)))
							v120 = v91 + int32(8)
							if base.Ui32(v99) <= base.Ui32(v120) {
								v123 = v97
							} else {
								v123 = int32(0)
							}
							if base.Ui32(v77) <= base.Ui32(v120+v123) {
								v127 = v116 + int32(9)
								if v127 == int32(0) {
								} else {
									base.MemoryCopy(m, v118, v77, v127)
								}
							} else {
								v131 = v99 - v77
								if v131 != 0 {
									base.MemoryCopy(m, v118, v77, v131)
								} else {
								}
								v135 = v116 - v131 + int32(9)
								if v135 == int32(0) {
								} else {
									v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746304, 0, 4)))
									base.MemoryCopy(m, v118+v131, v140+int32(12288), v135)
								}
							}
							F__Z15log_decrypt_mtrPhPKh(m, v118, v118+v116)
							mBase = m.M
							v148 = m.ExcPending
							if v148 != 0 {
								return int32(0)
							} else {
								v151 = F__ZN10recv_sys_t10parse_tailILb0ELNS_5storeE0EEENS_16parse_mtr_resultEPKhbm(m, v118, l0, v116+int32(13))
								mBase = m.M
								v152 = m.ExcPending
								if v152 != 0 {
									return int32(0)
								} else {
									v153 = v151
									m.G0 = v12 + int32(16)
									return v153
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN10recv_sys_t10parse_mmapILNS_5storeE2ELj3496507763EEENS_16parse_mtr_resultEb(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int64
	_ = v96
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	v10 = m.G0
	v11 = int32(16)
	v12 = v10 - v11
	m.G0 = v12
	v14 = m.G0
	v16 = v14 - v11
	m.G0 = v16
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746304, 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739364, 0, 4)))
	v22 = v19 + v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v22
	v27 = F__ZL15log_parse_startI8recv_bufEN10recv_sys_t16parse_mtr_resultERT_j(m, v16+int32(12), int32(8))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		return int32(0)
	} else {
		if v27 == int32(0) {
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746304, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739368, 0, 4))) = v22 - v35
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
			v41 = int32(13)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739364, 0, 4))) = v39 - v35 + v41
			v47 = F__ZN10recv_sys_t10parse_tailILb1ELNS_5storeE2EEENS_16parse_mtr_resultEPKhbm(m, v22, l0, v39-v22+v41)
			mBase = m.M
			v48 = m.ExcPending
			if v48 != 0 {
				return int32(0)
			} else {
				v49 = v47
				m.G0 = v16 + int32(16)
				if v49 != int32(1) {
					v137 = v49
					m.G0 = v12 + int32(16)
					return v137
				} else {
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746328, 0, 4)))
					if v58 != 0 {
						v137 = int32(1)
						m.G0 = v12 + int32(16)
						return v137
					} else {
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746304, 0, 4)))
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739364, 0, 4)))
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739360, 0, 4)))
						if v63 == v65 {
							v67 = int32(12288)
						} else {
							v67 = v63
						}
						v68 = v60 + v67
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v68
						v73 = F__ZL15log_parse_startI9recv_ringEN10recv_sys_t16parse_mtr_resultERT_j(m, v12+int32(12), int32(8))
						mBase = m.M
						v74 = m.ExcPending
						if v74 != 0 {
							return int32(0)
						} else {
							if v73 != 0 {
								v137 = v73
								m.G0 = v12 + int32(16)
								return v137
							} else {
								v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746304, 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739368, 0, 4))) = v68 - v77
								v81 = int32(12288)
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
								v84 = v82 + int32(13)
								v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739360, 0, 4)))
								v88 = v81 - v87
								v90 = v77 + v87
								if base.Ui32(v90) <= base.Ui32(v84) {
									v92 = v88
								} else {
									v92 = int32(0)
								}
								v94 = v84 + v92 - v77
								v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746208, 0, 8)))
								if v96 == base.I64_extend_i32_u(v94) {
									v99 = v81
								} else {
									v99 = v94
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739364, 0, 4))) = v99
								v103 = v82 - v68
								v107 = (v87-int32(12288))&(v103>>(uint(int32(31))%32)) + v103
								v109 = v82 + int32(8)
								if base.Ui32(v90) <= base.Ui32(v109) {
									v112 = v88
								} else {
									v112 = int32(0)
								}
								if base.Ui32(v68) <= base.Ui32(v109+v112) {
									v130 = v68
								} else {
									v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739432, 0, 4)))
									v117 = v90 - v68
									if v117 != 0 {
										base.MemoryCopy(m, v116, v68, v117)
									} else {
									}
									v121 = v107 - v117 + int32(9)
									if v121 == int32(0) {
										v130 = v116
									} else {
										v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746304, 0, 4)))
										base.MemoryCopy(m, v116+v117, v126+int32(12288), v121)
										v130 = v116
									}
								}
								v135 = F__ZN10recv_sys_t10parse_tailILb1ELNS_5storeE2EEENS_16parse_mtr_resultEPKhbm(m, v130, l0, v107+int32(13))
								mBase = m.M
								v136 = m.ExcPending
								if v136 != 0 {
									return int32(0)
								} else {
									v137 = v135
									m.G0 = v12 + int32(16)
									return v137
								}
							}
						}
					}
				}
			}
		} else {
			v49 = v27
			m.G0 = v16 + int32(16)
			if v49 != int32(1) {
				v137 = v49
				m.G0 = v12 + int32(16)
				return v137
			} else {
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746328, 0, 4)))
				if v58 != 0 {
					v137 = int32(1)
					m.G0 = v12 + int32(16)
					return v137
				} else {
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746304, 0, 4)))
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739364, 0, 4)))
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739360, 0, 4)))
					if v63 == v65 {
						v67 = int32(12288)
					} else {
						v67 = v63
					}
					v68 = v60 + v67
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v68
					v73 = F__ZL15log_parse_startI9recv_ringEN10recv_sys_t16parse_mtr_resultERT_j(m, v12+int32(12), int32(8))
					mBase = m.M
					v74 = m.ExcPending
					if v74 != 0 {
						return int32(0)
					} else {
						if v73 != 0 {
							v137 = v73
							m.G0 = v12 + int32(16)
							return v137
						} else {
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746304, 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739368, 0, 4))) = v68 - v77
							v81 = int32(12288)
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
							v84 = v82 + int32(13)
							v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739360, 0, 4)))
							v88 = v81 - v87
							v90 = v77 + v87
							if base.Ui32(v90) <= base.Ui32(v84) {
								v92 = v88
							} else {
								v92 = int32(0)
							}
							v94 = v84 + v92 - v77
							v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746208, 0, 8)))
							if v96 == base.I64_extend_i32_u(v94) {
								v99 = v81
							} else {
								v99 = v94
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739364, 0, 4))) = v99
							v103 = v82 - v68
							v107 = (v87-int32(12288))&(v103>>(uint(int32(31))%32)) + v103
							v109 = v82 + int32(8)
							if base.Ui32(v90) <= base.Ui32(v109) {
								v112 = v88
							} else {
								v112 = int32(0)
							}
							if base.Ui32(v68) <= base.Ui32(v109+v112) {
								v130 = v68
							} else {
								v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739432, 0, 4)))
								v117 = v90 - v68
								if v117 != 0 {
									base.MemoryCopy(m, v116, v68, v117)
								} else {
								}
								v121 = v107 - v117 + int32(9)
								if v121 == int32(0) {
									v130 = v116
								} else {
									v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746304, 0, 4)))
									base.MemoryCopy(m, v116+v117, v126+int32(12288), v121)
									v130 = v116
								}
							}
							v135 = F__ZN10recv_sys_t10parse_tailILb1ELNS_5storeE2EEENS_16parse_mtr_resultEPKhbm(m, v130, l0, v107+int32(13))
							mBase = m.M
							v136 = m.ExcPending
							if v136 != 0 {
								return int32(0)
							} else {
								v137 = v135
								m.G0 = v12 + int32(16)
								return v137
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN10recv_sys_t13wait_for_poolEm(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int64
	_ = v23
	var v26 int32
	_ = v26
	v4 = F___pthread_mutex_unlock(m, int32(18739328))
	mBase = m.M
	F__Z34os_aio_wait_until_no_pending_readsb(m, int32(0))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		F__Z35os_aio_wait_until_no_pending_writesb(m, int32(0))
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return
		} else {
			v12 = F___pthread_mutex_lock(m, int32(18739328))
			mBase = m.M
			F__ZN10recv_sys_t15garbage_collectEv(m)
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				return
			} else {
				v15 = int32(18742272)
				v16 = F___pthread_mutex_lock(m, v15)
				mBase = m.M
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742772, 0, 4)))
				v20 = F___pthread_mutex_unlock(m, v15)
				mBase = m.M
				if base.Ui32(v18) < base.Ui32(l0) {
					v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739376, 0, 8)))
					F__Z20buf_flush_sync_batchyb(m, v23, int32(0))
					mBase = m.M
					v26 = m.ExcPending
					if v26 != 0 {
						return
					} else {
						return
					}
				} else {
					return
				}
			}
		}
	}
}
