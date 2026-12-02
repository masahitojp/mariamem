package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_X509_CA_num(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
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
	var v78 int32
	_ = v78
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
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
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
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	v2 = int32(0)
	if l0 == v2 {
		v163 = v2
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v7 == int32(0) {
			v163 = v2
		} else {
			v14 = F___pthread_mutex_lock(m, v7+int32(92))
			mBase = m.M
			if v14 != 0 {
				v163 = v2
			} else {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
				if v16 == int32(0) {
					v28 = v2
				} else {
					v20 = v16
					v21 = v2
					for {
						v24 = v21 + int32(1)
						v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 120, 4)))
						if v25 != 0 {
							v20 = v25
							v21 = v24
							continue
						} else {
							break
						}
						break
					}
					v28 = v24
				}
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
				if v30 != 0 {
					v32 = v30
					v33 = v28
					for {
						v36 = v33 + int32(1)
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 120, 4)))
						if v37 != 0 {
							v32 = v37
							v33 = v36
							continue
						} else {
							break
						}
						break
					}
					v40 = v36
				} else {
					v40 = v28
				}
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
				if v42 != 0 {
					v44 = v42
					v45 = v40
					for {
						v48 = v45 + int32(1)
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 120, 4)))
						if v49 != 0 {
							v44 = v49
							v45 = v48
							continue
						} else {
							break
						}
						break
					}
					v52 = v48
				} else {
					v52 = v40
				}
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
				if v54 != 0 {
					v56 = v54
					v57 = v52
					for {
						v60 = v57 + int32(1)
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 120, 4)))
						if v61 != 0 {
							v56 = v61
							v57 = v60
							continue
						} else {
							break
						}
						break
					}
					v64 = v60
				} else {
					v64 = v52
				}
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
				if v66 != 0 {
					v68 = v66
					v69 = v64
					for {
						v72 = v69 + int32(1)
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 120, 4)))
						if v73 != 0 {
							v68 = v73
							v69 = v72
							continue
						} else {
							break
						}
						break
					}
					v76 = v72
				} else {
					v76 = v64
				}
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
				if v78 != 0 {
					v80 = v78
					v81 = v76
					for {
						v84 = v81 + int32(1)
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 120, 4)))
						if v85 != 0 {
							v80 = v85
							v81 = v84
							continue
						} else {
							break
						}
						break
					}
					v88 = v84
				} else {
					v88 = v76
				}
				v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
				if v90 != 0 {
					v92 = v90
					v93 = v88
					for {
						v96 = v93 + int32(1)
						v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 120, 4)))
						if v97 != 0 {
							v92 = v97
							v93 = v96
							continue
						} else {
							break
						}
						break
					}
					v100 = v96
				} else {
					v100 = v88
				}
				v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
				if v102 != 0 {
					v104 = v102
					v105 = v100
					for {
						v108 = v105 + int32(1)
						v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 120, 4)))
						if v109 != 0 {
							v104 = v109
							v105 = v108
							continue
						} else {
							break
						}
						break
					}
					v112 = v108
				} else {
					v112 = v100
				}
				v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 4)))
				if v114 != 0 {
					v116 = v114
					v117 = v112
					for {
						v120 = v117 + int32(1)
						v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 120, 4)))
						if v121 != 0 {
							v116 = v121
							v117 = v120
							continue
						} else {
							break
						}
						break
					}
					v124 = v120
				} else {
					v124 = v112
				}
				v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 36, 4)))
				if v126 != 0 {
					v128 = v126
					v129 = v124
					for {
						v132 = v129 + int32(1)
						v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 120, 4)))
						if v133 != 0 {
							v128 = v133
							v129 = v132
							continue
						} else {
							break
						}
						break
					}
					v136 = v132
				} else {
					v136 = v124
				}
				v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 4)))
				if v138 != 0 {
					v140 = v138
					v141 = v136
					for {
						v144 = v141 + int32(1)
						v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 120, 4)))
						if v145 != 0 {
							v140 = v145
							v141 = v144
							continue
						} else {
							break
						}
						break
					}
					v148 = v144
				} else {
					v148 = v136
				}
				v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
				if v150 != 0 {
					v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4)))
					v153 = v151 + v148
				} else {
					v153 = v148
				}
				v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v159 = F___pthread_mutex_unlock(m, v154+int32(92))
				mBase = m.M
				v163 = v153
			}
		}
	}
	return v163
}
func F_wolfSSL_X509_CRL_get_signature(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	v7 = int32(-173)
	if l0 == int32(0) {
		v31 = v7
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v10 == int32(0) {
			v31 = v7
		} else {
			if l2 == int32(0) {
				v31 = v7
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
				if v15 == int32(0) {
					v31 = v7
				} else {
					if l1 != 0 {
						v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 268, 4)))
						v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						if v20 < v19 {
							v31 = int32(-132)
						} else {
							if v19 != 0 {
								base.MemoryCopy(m, l1, v15, v19)
							} else {
							}
							v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v26 = v23
							v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 268, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v27
							v31 = int32(1)
						}
					} else {
						v26 = v10
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 268, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v27
						v31 = int32(1)
					}
				}
			}
		}
	}
	return v31
}
func F_wolfSSL_X509_EXTENSION_get_critical(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		return v6
	}
}
func F_wolfSSL_X509_EXTENSION_set_object(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	if l0 == int32(0) {
		return int32(0)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v10 == int32(0) {
			v50 = F_wolfSSL_ASN1_OBJECT_dup(m, l1)
			mBase = m.M
			v51 = m.ExcPending
			if v51 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v50
				return int32(1)
			}
		} else {
			v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 1))))
			if v13&int32(2) != 0 {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
				if v16 != 0 {
					F_wolfSSL_Free(m, v16)
					mBase = m.M
					v20 = m.ExcPending
					if v20 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = int32(0)
						v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 4)))
						if v24 != 0 {
							v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 1))))
							if v25&int32(1) == int32(0) {
								F_wolfSSL_Free(m, v24)
								mBase = m.M
								v37 = m.ExcPending
								if v37 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 4))) = int32(0)
									v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 1))))
									if v41&int32(1) == int32(0) {
										v50 = F_wolfSSL_ASN1_OBJECT_dup(m, l1)
										mBase = m.M
										v51 = m.ExcPending
										if v51 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v50
											return int32(1)
										}
									} else {
										F_wolfSSL_Free(m, v10)
										mBase = m.M
										v47 = m.ExcPending
										if v47 != 0 {
											return int32(0)
										} else {
											v50 = F_wolfSSL_ASN1_OBJECT_dup(m, l1)
											mBase = m.M
											v51 = m.ExcPending
											if v51 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v50
												return int32(1)
											}
										}
									}
								}
							} else {
								v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4)))
								if v30 == int32(0) {
									F_wolfSSL_Free(m, v24)
									mBase = m.M
									v37 = m.ExcPending
									if v37 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 4))) = int32(0)
										v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 1))))
										if v41&int32(1) == int32(0) {
											v50 = F_wolfSSL_ASN1_OBJECT_dup(m, l1)
											mBase = m.M
											v51 = m.ExcPending
											if v51 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v50
												return int32(1)
											}
										} else {
											F_wolfSSL_Free(m, v10)
											mBase = m.M
											v47 = m.ExcPending
											if v47 != 0 {
												return int32(0)
											} else {
												v50 = F_wolfSSL_ASN1_OBJECT_dup(m, l1)
												mBase = m.M
												v51 = m.ExcPending
												if v51 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v50
													return int32(1)
												}
											}
										}
									}
								} else {
									F_wolfSSL_Free(m, v30)
									mBase = m.M
									v34 = m.ExcPending
									if v34 != 0 {
										return int32(0)
									} else {
										F_wolfSSL_Free(m, v24)
										mBase = m.M
										v37 = m.ExcPending
										if v37 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 4))) = int32(0)
											v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 1))))
											if v41&int32(1) == int32(0) {
												v50 = F_wolfSSL_ASN1_OBJECT_dup(m, l1)
												mBase = m.M
												v51 = m.ExcPending
												if v51 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v50
													return int32(1)
												}
											} else {
												F_wolfSSL_Free(m, v10)
												mBase = m.M
												v47 = m.ExcPending
												if v47 != 0 {
													return int32(0)
												} else {
													v50 = F_wolfSSL_ASN1_OBJECT_dup(m, l1)
													mBase = m.M
													v51 = m.ExcPending
													if v51 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v50
														return int32(1)
													}
												}
											}
										}
									}
								}
							}
						} else {
							v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 1))))
							if v41&int32(1) == int32(0) {
								v50 = F_wolfSSL_ASN1_OBJECT_dup(m, l1)
								mBase = m.M
								v51 = m.ExcPending
								if v51 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v50
									return int32(1)
								}
							} else {
								F_wolfSSL_Free(m, v10)
								mBase = m.M
								v47 = m.ExcPending
								if v47 != 0 {
									return int32(0)
								} else {
									v50 = F_wolfSSL_ASN1_OBJECT_dup(m, l1)
									mBase = m.M
									v51 = m.ExcPending
									if v51 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v50
										return int32(1)
									}
								}
							}
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = int32(0)
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 4)))
					if v24 != 0 {
						v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 1))))
						if v25&int32(1) == int32(0) {
							F_wolfSSL_Free(m, v24)
							mBase = m.M
							v37 = m.ExcPending
							if v37 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 4))) = int32(0)
								v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 1))))
								if v41&int32(1) == int32(0) {
									v50 = F_wolfSSL_ASN1_OBJECT_dup(m, l1)
									mBase = m.M
									v51 = m.ExcPending
									if v51 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v50
										return int32(1)
									}
								} else {
									F_wolfSSL_Free(m, v10)
									mBase = m.M
									v47 = m.ExcPending
									if v47 != 0 {
										return int32(0)
									} else {
										v50 = F_wolfSSL_ASN1_OBJECT_dup(m, l1)
										mBase = m.M
										v51 = m.ExcPending
										if v51 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v50
											return int32(1)
										}
									}
								}
							}
						} else {
							v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4)))
							if v30 == int32(0) {
								F_wolfSSL_Free(m, v24)
								mBase = m.M
								v37 = m.ExcPending
								if v37 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 4))) = int32(0)
									v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 1))))
									if v41&int32(1) == int32(0) {
										v50 = F_wolfSSL_ASN1_OBJECT_dup(m, l1)
										mBase = m.M
										v51 = m.ExcPending
										if v51 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v50
											return int32(1)
										}
									} else {
										F_wolfSSL_Free(m, v10)
										mBase = m.M
										v47 = m.ExcPending
										if v47 != 0 {
											return int32(0)
										} else {
											v50 = F_wolfSSL_ASN1_OBJECT_dup(m, l1)
											mBase = m.M
											v51 = m.ExcPending
											if v51 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v50
												return int32(1)
											}
										}
									}
								}
							} else {
								F_wolfSSL_Free(m, v30)
								mBase = m.M
								v34 = m.ExcPending
								if v34 != 0 {
									return int32(0)
								} else {
									F_wolfSSL_Free(m, v24)
									mBase = m.M
									v37 = m.ExcPending
									if v37 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 4))) = int32(0)
										v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 1))))
										if v41&int32(1) == int32(0) {
											v50 = F_wolfSSL_ASN1_OBJECT_dup(m, l1)
											mBase = m.M
											v51 = m.ExcPending
											if v51 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v50
												return int32(1)
											}
										} else {
											F_wolfSSL_Free(m, v10)
											mBase = m.M
											v47 = m.ExcPending
											if v47 != 0 {
												return int32(0)
											} else {
												v50 = F_wolfSSL_ASN1_OBJECT_dup(m, l1)
												mBase = m.M
												v51 = m.ExcPending
												if v51 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v50
													return int32(1)
												}
											}
										}
									}
								}
							}
						}
					} else {
						v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 1))))
						if v41&int32(1) == int32(0) {
							v50 = F_wolfSSL_ASN1_OBJECT_dup(m, l1)
							mBase = m.M
							v51 = m.ExcPending
							if v51 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v50
								return int32(1)
							}
						} else {
							F_wolfSSL_Free(m, v10)
							mBase = m.M
							v47 = m.ExcPending
							if v47 != 0 {
								return int32(0)
							} else {
								v50 = F_wolfSSL_ASN1_OBJECT_dup(m, l1)
								mBase = m.M
								v51 = m.ExcPending
								if v51 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v50
									return int32(1)
								}
							}
						}
					}
				}
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 4)))
				if v24 != 0 {
					v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 1))))
					if v25&int32(1) == int32(0) {
						F_wolfSSL_Free(m, v24)
						mBase = m.M
						v37 = m.ExcPending
						if v37 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 4))) = int32(0)
							v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 1))))
							if v41&int32(1) == int32(0) {
								v50 = F_wolfSSL_ASN1_OBJECT_dup(m, l1)
								mBase = m.M
								v51 = m.ExcPending
								if v51 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v50
									return int32(1)
								}
							} else {
								F_wolfSSL_Free(m, v10)
								mBase = m.M
								v47 = m.ExcPending
								if v47 != 0 {
									return int32(0)
								} else {
									v50 = F_wolfSSL_ASN1_OBJECT_dup(m, l1)
									mBase = m.M
									v51 = m.ExcPending
									if v51 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v50
										return int32(1)
									}
								}
							}
						}
					} else {
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4)))
						if v30 == int32(0) {
							F_wolfSSL_Free(m, v24)
							mBase = m.M
							v37 = m.ExcPending
							if v37 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 4))) = int32(0)
								v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 1))))
								if v41&int32(1) == int32(0) {
									v50 = F_wolfSSL_ASN1_OBJECT_dup(m, l1)
									mBase = m.M
									v51 = m.ExcPending
									if v51 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v50
										return int32(1)
									}
								} else {
									F_wolfSSL_Free(m, v10)
									mBase = m.M
									v47 = m.ExcPending
									if v47 != 0 {
										return int32(0)
									} else {
										v50 = F_wolfSSL_ASN1_OBJECT_dup(m, l1)
										mBase = m.M
										v51 = m.ExcPending
										if v51 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v50
											return int32(1)
										}
									}
								}
							}
						} else {
							F_wolfSSL_Free(m, v30)
							mBase = m.M
							v34 = m.ExcPending
							if v34 != 0 {
								return int32(0)
							} else {
								F_wolfSSL_Free(m, v24)
								mBase = m.M
								v37 = m.ExcPending
								if v37 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 4))) = int32(0)
									v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 1))))
									if v41&int32(1) == int32(0) {
										v50 = F_wolfSSL_ASN1_OBJECT_dup(m, l1)
										mBase = m.M
										v51 = m.ExcPending
										if v51 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v50
											return int32(1)
										}
									} else {
										F_wolfSSL_Free(m, v10)
										mBase = m.M
										v47 = m.ExcPending
										if v47 != 0 {
											return int32(0)
										} else {
											v50 = F_wolfSSL_ASN1_OBJECT_dup(m, l1)
											mBase = m.M
											v51 = m.ExcPending
											if v51 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v50
												return int32(1)
											}
										}
									}
								}
							}
						}
					}
				} else {
					v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 1))))
					if v41&int32(1) == int32(0) {
						v50 = F_wolfSSL_ASN1_OBJECT_dup(m, l1)
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v50
							return int32(1)
						}
					} else {
						F_wolfSSL_Free(m, v10)
						mBase = m.M
						v47 = m.ExcPending
						if v47 != 0 {
							return int32(0)
						} else {
							v50 = F_wolfSSL_ASN1_OBJECT_dup(m, l1)
							mBase = m.M
							v51 = m.ExcPending
							if v51 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v50
								return int32(1)
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_X509_LOOKUP_add_dir(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v6 int32
	_ = v6
	if l0 != 0 {
		v6 = int32(-464)
	} else {
		v6 = int32(0)
	}
	return v6
}
func F_wolfSSL_X509_LOOKUP_hash_dir(m *base.Module) int32 {
	return int32(18532340)
}
func F_wolfSSL_X509_REQ_get_attr_count(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	v2 = int32(0)
	if l0 == v2 {
		v10 = v2
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4)))
		if v5 == int32(0) {
			v10 = v2
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
			v10 = v8
		}
	}
	return v10
}
func F_wolfSSL_X509_REVOKED_get_ext_count(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	v2 = int32(0)
	if l0 == v2 {
		v10 = v2
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v5 == int32(0) {
			v10 = v2
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
			v10 = v8
		}
	}
	return v10
}
func F_wolfSSL_X509_STORE_CTX_get_error(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
		return v6
	}
}
func F_wolfSSL_X509_STORE_CTX_init(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v34 int32
	_ = v34
	var v37, v37__h uint64
	_, _ = v37, v37__h
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v64 int64
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	if l0 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l1
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v14 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v18 = v14
	goto L7
L5:
	;
	goto L6
L6:
	;
	v34 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v34
	v37, v37__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(32), v37, v37__h)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v40 == v34 {
		goto L13
	} else {
		goto L14
	}
L7:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
	F_wolfSSL_Free(m, v18)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(0)
	goto L6
L9:
	;
	return int32(0)
L10:
	;
	if v21 != 0 {
		v18 = v21
		goto L7
	} else {
		goto L11
	}
L11:
	;
	goto L8
L12:
	;
	return v89
L13:
	;
	v44 = F_wolfSSL_Malloc(m, int32(336))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L9
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v53 = int32(1)
	if l1 == int32(0) {
		v89 = v53
		goto L12
	} else {
		goto L18
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v44
	if v44 == int32(0) {
		v89 = v34
		goto L12
	} else {
		goto L17
	}
L17:
	;
	base.MemoryFill(m, v44, int32(0), int32(336))
	goto L15
L18:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v56 == int32(0) {
		v89 = v53
		goto L12
	} else {
		goto L19
	}
L19:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 20, 4)))
	if v59&int32(2) == int32(0) {
		v77 = v59
		goto L20
	} else {
		goto L21
	}
L20:
	;
	if v77&int32(2097152) == int32(0) {
		v89 = v53
		goto L12
	} else {
		goto L23
	}
L21:
	;
	v64 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 8)))
	if v64 == int64(0) {
		v77 = v59
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 8))) = v64
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 20, 4))) = v70 | int32(2)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 20, 4)))
	v77 = v75
	goto L20
L23:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 20, 4))) = v84 | int32(2097152)
	v89 = v53
	goto L12
}
func F_wolfSSL_X509_STORE_up_ref(m *base.Module, l0 int32) int32 {
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	if l0 == int32(0) {
		return int32(0)
	} else {
		v8 = int32(1)
		v10 = base.AtomicRmwAdd32(m, l0+int32(32), int32(0), v8)
		return v8
	}
}
func F_wolfSSL_X509_check_ip_asc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v20 int32
	_ = v20
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	v4 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(1424)
	m.G0 = v7
	if l0 == v4 {
		v134 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v7 + int32(1424)
	return v134
L2:
	;
	if l1 == int32(0) {
		v134 = v4
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	if v13 == int32(0) {
		v134 = v4
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	v18 = int32(0)
	v19, v19__h = 0x0, 0x0
	if v7 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v54 = int32(0)
	v58 = F_ParseCertRelative(m, v7, v54, v54, v54, v54)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v20 = int32(0)
	base.MemoryFill(m, v7, v20, int32(1420))
	v23, v23__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v7, int32(1272), v23, v23__h)
	v26 = int32(12)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1148, 1))) = uint8(v26)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1136, 1))) = uint8(v26)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1124, 1))) = uint8(v26)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1112, 1))) = uint8(v26)
	v34 = int32(19)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1100, 1))) = uint8(v34)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1088, 1))) = uint8(v26)
	v38 = int32(127)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1006, 2))) = uint16(v38)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 856, 4))) = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 852, 4))) = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 844, 4))) = v16
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 116, 1))) = uint8(v26)
	base.Simd_p_v128_store(m, v7, int32(1256), v19, v19__h)
	base.Simd_p_v128_store(m, v7, int32(1288), v19, v19__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1304, 4))) = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1252, 4))) = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1276, 4))) = int32(-2)
	goto L8
L7:
	;
	goto L8
L8:
	;
	goto L5
L9:
	;
	return int32(0)
L10:
	;
	if v58 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v64 = int32(0)
	v69 = F_strlen(m, l1)
	mBase = m.M
	if v7 == v64 {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	v130 = v4
	goto L13
L13:
	;
	F_FreeDecodedCert(m, v7)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L9
	} else {
		goto L39
	}
L14:
	;
	v130 = base.B2i32(v127 == int32(0))
	goto L13
L15:
	;
	v127 = int32(-173)
	goto L14
L16:
	;
	goto L17
L17:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 4)))
	if v73 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v127 = v118
	goto L14
L19:
	;
	v76 = v73
	v77 = v64
	goto L22
L20:
	;
	goto L21
L21:
	;
	v106 = int32(0)
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 108, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 112, 4)))
	v111 = F_MatchDomainName(m, v108, v109, l1, v69, v106)
	mBase = m.M
	if v111 != 0 {
		goto L36
	} else {
		goto L37
	}
L22:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4)))
	if v81 != int32(7) {
		v98 = v77
		goto L24
	} else {
		goto L25
	}
L23:
	;
	if v98 != int32(1) {
		goto L33
	} else {
		goto L34
	}
L24:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	if v100 != 0 {
		v76 = v100
		v77 = v98
		goto L22
	} else {
		goto L32
	}
L25:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 4)))
	v87 = F_MatchDomainName(m, v84, v85, l1, v69, int32(0))
	mBase = m.M
	if v87 != 0 {
		v118 = v64
		goto L18
	} else {
		goto L26
	}
L26:
	;
	if v84 == int32(0) {
		v98 = v77
		goto L24
	} else {
		goto L27
	}
L27:
	;
	if v85 == int32(0) {
		v98 = v77
		goto L24
	} else {
		goto L28
	}
L28:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))))
	if v93 == int32(42) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v96 = int32(-1)
	goto L31
L30:
	;
	v96 = v77
	goto L31
L31:
	;
	v98 = v96
	goto L24
L32:
	;
	goto L23
L33:
	;
	v105 = int32(-322)
	goto L35
L34:
	;
	v105 = int32(0)
	goto L35
L35:
	;
	v127 = v105
	goto L14
L36:
	;
	v112 = v106
	goto L38
L37:
	;
	v112 = int32(-322)
	goto L38
L38:
	;
	v118 = v112
	goto L18
L39:
	;
	v134 = v130
	goto L1
}
func F_wolfSSL_X509_check_issued(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v84 int32
	_ = v84
	v6 = int32(29)
	if l0 == int32(0) {
		v84 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v84
L2:
	;
	if l1 == int32(0) {
		v84 = v6
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 760, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2052, 4)))
	if v11 != v12 {
		v84 = v6
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 752, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2044, 4)))
	v16 = int32(0)
	if v11 == v16 {
		v40 = v16
		goto L6
	} else {
		goto L7
	}
L5:
	;
	if v40 != 0 {
		v84 = v6
		goto L1
	} else {
		goto L14
	}
L6:
	;
	goto L5
L7:
	;
	v21 = v14
	v22 = v15
	v23 = v11
	goto L8
L8:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	if v27 == v28 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v40 = v27 - v28
	goto L6
L10:
	;
	v30 = int32(1)
	v35 = v23 - v30
	if v35 != 0 {
		v21 = v21 + v30
		v22 = v22 + v30
		v23 = v35
		goto L8
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	goto L9
L13:
	;
	v40 = v16
	goto L6
L14:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	if v43 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v84 = int32(0)
	goto L1
L16:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	if v46 == int32(0) {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 328, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
	if v49 != v50 {
		v84 = v6
		goto L1
	} else {
		goto L18
	}
L18:
	;
	v52 = int32(0)
	if v49 == v52 {
		v76 = v52
		goto L20
	} else {
		goto L21
	}
L19:
	;
	if v76 != 0 {
		v84 = v6
		goto L1
	} else {
		goto L28
	}
L20:
	;
	goto L19
L21:
	;
	v57 = v43
	v58 = v46
	v59 = v49
	goto L22
L22:
	;
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
	if v63 == v64 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v76 = v63 - v64
	goto L20
L24:
	;
	v66 = int32(1)
	v71 = v59 - v66
	if v71 != 0 {
		v57 = v57 + v66
		v58 = v58 + v66
		v59 = v71
		goto L22
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	goto L23
L27:
	;
	v76 = v52
	goto L20
L28:
	;
	goto L15
}
func F_wolfSSL_X509_ext_isSet_by_NID(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v32 int32
	_ = v32
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	v3 = int32(0)
	if l0 == v3 {
		v69 = v3
		return v69
	} else {
		if l1 <= int32(2146180521) {
			if l1 <= int32(2145131945) {
				if l1 == int32(67109166) {
					v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
					v69 = int32(base.Ui32(v64)>>(uint(int32(2))%32)) & int32(1)
					return v69
				} else {
					if l1 != int32(2145000874) {
						v69 = v3
						return v69
					} else {
						v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
						return base.B2i32(v14 != int32(0))
					}
				}
			} else {
				if l1 == int32(2145131946) {
					v54 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
					return int32(base.Ui32(v54) >> (uint(int32(15)) % 32))
				} else {
					if l1 != int32(2145394090) {
						v69 = v3
						return v69
					} else {
						v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
						return v22 & int32(1)
					}
				}
			}
		} else {
			if l1 <= int32(2146442665) {
				if l1 == int32(2146180522) {
					v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
					return int32(base.Ui32(v48)>>(uint(int32(10))%32)) & int32(1)
				} else {
					if l1 != int32(2146311594) {
						v69 = v3
						return v69
					} else {
						v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
						return int32(base.Ui32(v32)>>(uint(int32(13))%32)) & int32(1)
					}
				}
			} else {
				if l1 == int32(2146442666) {
					v58 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
					return int32(base.Ui32(v58)>>(uint(int32(4))%32)) & int32(1)
				} else {
					if l1 != int32(2146508202) {
						v69 = v3
						return v69
					} else {
						v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
						return int32(base.Ui32(v42)>>(uint(int32(7))%32)) & int32(1)
					}
				}
			}
		}
	}
}
func F_wolfSSL_X509_get_aia_overflow(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 1))))
		return int32(base.Ui32(v6) >> (uint(int32(7)) % 32))
	}
}
func F_wolfSSL_X509_get_isSet_pathLength(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
		return int32(base.Ui32(v6)>>(uint(int32(12))%32)) & int32(1)
	}
}
func F_wolfSSL_X509_get_subject_name(m *base.Module, l0 int32) int32 {
	var v5 int32
	_ = v5
	if l0 != 0 {
		v5 = l0 + int32(2044)
	} else {
		v5 = int32(0)
	}
	return v5
}
func F_wolfSSL_X509_get_version(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		return v6 - base.B2i32(v6 != int32(0))
	}
}
func F_wolfSSL_X509_set_ext(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49, v49__h uint64
	_, _ = v49, v49__h
	var v50 int32
	_ = v50
	var v53, v53__h uint64
	_, _ = v53, v53__h
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v251 int32
	_ = v251
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v301 int32
	_ = v301
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v363 int32
	_ = v363
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v402 int32
	_ = v402
	var v412 int32
	_ = v412
	var v416 int32
	_ = v416
	var v422 int32
	_ = v422
	var v426 int32
	_ = v426
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v443 int32
	_ = v443
	var v447 int32
	_ = v447
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v463 int32
	_ = v463
	var v468 int32
	_ = v468
	var v481 int32
	_ = v481
	var v483 int32
	_ = v483
	var v486 int32
	_ = v486
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v521 int32
	_ = v521
	var v525 int32
	_ = v525
	var v533 int32
	_ = v533
	var v539 int32
	_ = v539
	var v542 int32
	_ = v542
	var v554 int32
	_ = v554
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v562 int32
	_ = v562
	var v566 int32
	_ = v566
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v574 int32
	_ = v574
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v593 int32
	_ = v593
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v605 int32
	_ = v605
	var v608 int32
	_ = v608
	var v613 int32
	_ = v613
	var v623 int32
	_ = v623
	var v627 int32
	_ = v627
	var v633 int32
	_ = v633
	var v637 int32
	_ = v637
	var v644 int32
	_ = v644
	var v646 int32
	_ = v646
	var v654 int32
	_ = v654
	var v658 int32
	_ = v658
	var v664 int32
	_ = v664
	var v667 int32
	_ = v667
	var v670 int32
	_ = v670
	var v671 int32
	_ = v671
	var v674 int32
	_ = v674
	var v679 int32
	_ = v679
	var v692 int32
	_ = v692
	var v694 int32
	_ = v694
	var v697 int32
	_ = v697
	var v708 int32
	_ = v708
	var v710 int32
	_ = v710
	var v732 int32
	_ = v732
	var v737 int32
	_ = v737
	var v741 int32
	_ = v741
	var v743 int32
	_ = v743
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v753 int32
	_ = v753
	var v759, v759__h uint64
	_, _ = v759, v759__h
	var v766 int32
	_ = v766
	var v769 int32
	_ = v769
	var v777 int32
	_ = v777
	var v781 int32
	_ = v781
	var v784 int32
	_ = v784
	var v817 int32
	_ = v817
	var v828 int32
	_ = v828
	var v835 int32
	_ = v835
	var v839 int32
	_ = v839
	var v843 int32
	_ = v843
	var v855 int32
	_ = v855
	var v856 int32
	_ = v856
	var v860 int32
	_ = v860
	var v872 int32
	_ = v872
	var v873 int32
	_ = v873
	var v877 int32
	_ = v877
	var v888 int32
	_ = v888
	var v895 int32
	_ = v895
	var v904 int32
	_ = v904
	var v913 int32
	_ = v913
	var v918 int32
	_ = v918
	var v923 int32
	_ = v923
	var v926 int32
	_ = v926
	var v931 int32
	_ = v931
	var v936 int32
	_ = v936
	var v938 int32
	_ = v938
	var v940 int32
	_ = v940
	var v953 int32
	_ = v953
	var v959 int32
	_ = v959
	var v963 int32
	_ = v963
	var v967 int32
	_ = v967
	var v979 int32
	_ = v979
	var v980 int32
	_ = v980
	var v983 int32
	_ = v983
	var v985 int32
	_ = v985
	var v986 int32
	_ = v986
	var v988 int32
	_ = v988
	var v990 int32
	_ = v990
	var v994 int32
	_ = v994
	var v995 int32
	_ = v995
	var v998 int32
	_ = v998
	var v999 int32
	_ = v999
	var v1002 int32
	_ = v1002
	var v1009 int32
	_ = v1009
	var v1011 int32
	_ = v1011
	var v1016 int32
	_ = v1016
	var v1017 int32
	_ = v1017
	var v1018, v1018__h uint64
	_, _ = v1018, v1018__h
	var v1021 int32
	_ = v1021
	var v1036 int32
	_ = v1036
	var v1037 int32
	_ = v1037
	var v1039 int32
	_ = v1039
	var v1045, v1045__h uint64
	_, _ = v1045, v1045__h
	var v1052 int32
	_ = v1052
	var v1055 int32
	_ = v1055
	var v1060 int32
	_ = v1060
	var v1063 int32
	_ = v1063
	var v1066 int32
	_ = v1066
	var v1070 int32
	_ = v1070
	var v1072 int32
	_ = v1072
	var v1073 int32
	_ = v1073
	var v1081 int32
	_ = v1081
	var v1084 int32
	_ = v1084
	var v1086 int32
	_ = v1086
	var v1089 int32
	_ = v1089
	var v1090 int32
	_ = v1090
	var v1094 int32
	_ = v1094
	var v1108 int32
	_ = v1108
	var v1109 int32
	_ = v1109
	var v1114 int32
	_ = v1114
	var v1116 int32
	_ = v1116
	var v1117 int32
	_ = v1117
	var v1118 int32
	_ = v1118
	var v1119 int32
	_ = v1119
	var v1126 int32
	_ = v1126
	var v1129 int32
	_ = v1129
	var v1134 int32
	_ = v1134
	var v1143 int32
	_ = v1143
	var v1147 int32
	_ = v1147
	var v1153 int32
	_ = v1153
	var v1157 int32
	_ = v1157
	var v1164 int32
	_ = v1164
	var v1167 int32
	_ = v1167
	var v1177 int32
	_ = v1177
	var v1178 int32
	_ = v1178
	var v1179 int32
	_ = v1179
	var v1185 int32
	_ = v1185
	var v1188 int32
	_ = v1188
	var v1189 int32
	_ = v1189
	var v1192 int32
	_ = v1192
	var v1197 int32
	_ = v1197
	var v1209 int32
	_ = v1209
	var v1212 int32
	_ = v1212
	var v1215 int32
	_ = v1215
	var v1217 int32
	_ = v1217
	var v1225 int32
	_ = v1225
	var v1228 int32
	_ = v1228
	var v1247 int32
	_ = v1247
	var v1265 int32
	_ = v1265
	var v1266 int32
	_ = v1266
	var v1267 int32
	_ = v1267
	var v1274 int32
	_ = v1274
	var v1277 int32
	_ = v1277
	var v1286 int32
	_ = v1286
	var v1289 int32
	_ = v1289
	var v1291 int32
	_ = v1291
	var v1294 int32
	_ = v1294
	var v1298 int32
	_ = v1298
	var v1301 int32
	_ = v1301
	var v1302 int32
	_ = v1302
	var v1306 int32
	_ = v1306
	var v1319 int32
	_ = v1319
	var v1320 int32
	_ = v1320
	var v1325 int32
	_ = v1325
	var v1327 int32
	_ = v1327
	var v1328 int32
	_ = v1328
	var v1329 int32
	_ = v1329
	var v1330 int32
	_ = v1330
	var v1337 int32
	_ = v1337
	var v1340 int32
	_ = v1340
	var v1345 int32
	_ = v1345
	var v1355 int32
	_ = v1355
	var v1359 int32
	_ = v1359
	var v1365 int32
	_ = v1365
	var v1369 int32
	_ = v1369
	var v1376 int32
	_ = v1376
	var v1378 int32
	_ = v1378
	var v1386 int32
	_ = v1386
	var v1390 int32
	_ = v1390
	var v1396 int32
	_ = v1396
	var v1399 int32
	_ = v1399
	var v1402 int32
	_ = v1402
	var v1403 int32
	_ = v1403
	var v1406 int32
	_ = v1406
	var v1411 int32
	_ = v1411
	var v1424 int32
	_ = v1424
	var v1426 int32
	_ = v1426
	var v1429 int32
	_ = v1429
	var v1440 int32
	_ = v1440
	var v1442 int32
	_ = v1442
	var v1464 int32
	_ = v1464
	var v1470 int32
	_ = v1470
	var v1472 int32
	_ = v1472
	var v1473 int32
	_ = v1473
	var v1474 int32
	_ = v1474
	var v1479 int32
	_ = v1479
	var v1483 int32
	_ = v1483
	var v1488 int32
	_ = v1488
	var v1489 int32
	_ = v1489
	var v1493 int32
	_ = v1493
	var v1497 int32
	_ = v1497
	var v1499, v1499__h uint64
	_, _ = v1499, v1499__h
	var v1500 int32
	_ = v1500
	var v1504 int32
	_ = v1504
	var v1507 int32
	_ = v1507
	var v1511 int32
	_ = v1511
	var v1512 int32
	_ = v1512
	var v1515 int32
	_ = v1515
	var v1518 int32
	_ = v1518
	var v1520 int32
	_ = v1520
	var v1524 int32
	_ = v1524
	var v1525 int32
	_ = v1525
	var v1529 int32
	_ = v1529
	var v1534 int32
	_ = v1534
	var v1536 int32
	_ = v1536
	var v1540 int32
	_ = v1540
	var v1541 int32
	_ = v1541
	var v1545 int32
	_ = v1545
	var v1548 int32
	_ = v1548
	var v1550 int32
	_ = v1550
	var v1554 int32
	_ = v1554
	var v1558 int32
	_ = v1558
	var v1561 int32
	_ = v1561
	var v1565 int32
	_ = v1565
	var v1566 int32
	_ = v1566
	var v1569 int32
	_ = v1569
	var v1572 int32
	_ = v1572
	var v1574 int32
	_ = v1574
	var v1578 int32
	_ = v1578
	var v1579 int32
	_ = v1579
	var v1583 int32
	_ = v1583
	var v1588 int32
	_ = v1588
	var v1590 int32
	_ = v1590
	var v1594 int32
	_ = v1594
	var v1595 int32
	_ = v1595
	var v1599 int32
	_ = v1599
	var v1602 int32
	_ = v1602
	var v1604 int32
	_ = v1604
	var v1608 int32
	_ = v1608
	var v1617 int32
	_ = v1617
	var v1618 int32
	_ = v1618
	var v1621, v1621__h uint64
	_, _ = v1621, v1621__h
	var v1622 int32
	_ = v1622
	var v1626 int32
	_ = v1626
	var v1631 int32
	_ = v1631
	var v1645 int32
	_ = v1645
	var v1647 int32
	_ = v1647
	var v1648 int32
	_ = v1648
	var v1652 int32
	_ = v1652
	var v1653 int32
	_ = v1653
	var v1657 int32
	_ = v1657
	var v1659 int32
	_ = v1659
	var v1661 int32
	_ = v1661
	var v1674 int32
	_ = v1674
	var v1676 int32
	_ = v1676
	var v1687 int32
	_ = v1687
	var v1688 int32
	_ = v1688
	var v1691 int32
	_ = v1691
	var v1693 int32
	_ = v1693
	var v1695 int32
	_ = v1695
	var v1698 int32
	_ = v1698
	var v1709 int32
	_ = v1709
	var v1711 int32
	_ = v1711
	var v1716 int32
	_ = v1716
	var v1719 int32
	_ = v1719
	var v1734 int32
	_ = v1734
	var v1737 int32
	_ = v1737
	var v1742 int32
	_ = v1742
	var v1746 int32
	_ = v1746
	var v1749 int32
	_ = v1749
	var v1753 int32
	_ = v1753
	var v1754 int32
	_ = v1754
	var v1759 int32
	_ = v1759
	var v1770 int32
	_ = v1770
	var v1772 int32
	_ = v1772
	var v1774 int32
	_ = v1774
	var v1775 int32
	_ = v1775
	var v1776 int32
	_ = v1776
	var v1781 int32
	_ = v1781
	var v1784 int32
	_ = v1784
	var v1785 int32
	_ = v1785
	var v1788 int32
	_ = v1788
	var v1790 int32
	_ = v1790
	var v1798 int32
	_ = v1798
	var v1799 int32
	_ = v1799
	var v1803 int32
	_ = v1803
	var v1806, v1806__h uint64
	_, _ = v1806, v1806__h
	var v1819 int32
	_ = v1819
	var v1822 int32
	_ = v1822
	var v1823 int32
	_ = v1823
	var v1826 int32
	_ = v1826
	var v1828 int32
	_ = v1828
	var v1831 int32
	_ = v1831
	var v1832 int32
	_ = v1832
	var v1839 int32
	_ = v1839
	var v1842 int32
	_ = v1842
	var v1845 int64
	_ = v1845
	var v1850 int32
	_ = v1850
	var v1852 int32
	_ = v1852
	var v1853 int32
	_ = v1853
	var v1854, v1854__h uint64
	_, _ = v1854, v1854__h
	var v1860 int32
	_ = v1860
	var v1861 int32
	_ = v1861
	var v1865 int64
	_ = v1865
	var v1868 int32
	_ = v1868
	var v1872 int32
	_ = v1872
	var v1878 int32
	_ = v1878
	var v1885 int32
	_ = v1885
	var v1889 int32
	_ = v1889
	var v1890 int32
	_ = v1890
	var v1893 int32
	_ = v1893
	var v1894 int32
	_ = v1894
	var v1904 int32
	_ = v1904
	var v1907 int32
	_ = v1907
	var v1923 int32
	_ = v1923
	var v1925 int32
	_ = v1925
	var v1926 int32
	_ = v1926
	var v1939 int32
	_ = v1939
	var v1941 int32
	_ = v1941
	var v1952 int32
	_ = v1952
	var v1953 int32
	_ = v1953
	var v1956 int32
	_ = v1956
	var v1958 int32
	_ = v1958
	var v1960 int32
	_ = v1960
	var v1962 int32
	_ = v1962
	var v1973 int32
	_ = v1973
	var v1975 int32
	_ = v1975
	var v1988 int32
	_ = v1988
	var v2002 int32
	_ = v2002
	var v2005 int32
	_ = v2005
	var v2014 int32
	_ = v2014
	var v2016 int32
	_ = v2016
	var v2017 int32
	_ = v2017
	var v2030 int32
	_ = v2030
	var v2032 int32
	_ = v2032
	var v2043 int32
	_ = v2043
	var v2044 int32
	_ = v2044
	var v2047 int32
	_ = v2047
	var v2049 int32
	_ = v2049
	var v2051 int32
	_ = v2051
	var v2053 int32
	_ = v2053
	var v2064 int32
	_ = v2064
	var v2066 int32
	_ = v2066
	var v2092 int32
	_ = v2092
	var v2094 int32
	_ = v2094
	var v2098 int32
	_ = v2098
	var v2100 int32
	_ = v2100
	var v2102 int32
	_ = v2102
	var v2104 int32
	_ = v2104
	var v2105 int32
	_ = v2105
	var v2126 int32
	_ = v2126
	var v2131 int32
	_ = v2131
	var v2135 int32
	_ = v2135
	var v2137 int32
	_ = v2137
	var v2140 int32
	_ = v2140
	var v2141 int32
	_ = v2141
	var v2145 int32
	_ = v2145
	var v2149 int32
	_ = v2149
	var v2151 int32
	_ = v2151
	var v2153 int32
	_ = v2153
	var v2155 int32
	_ = v2155
	var v2175 int32
	_ = v2175
	var v2176 int32
	_ = v2176
	var v2180 int32
	_ = v2180
	var v2185 int32
	_ = v2185
	var v2186 int32
	_ = v2186
	var v2188 int32
	_ = v2188
	var v2194 int32
	_ = v2194
	var v2196 int32
	_ = v2196
	var v2197 int32
	_ = v2197
	var v2199 int32
	_ = v2199
	var v2204 int32
	_ = v2204
	var v2212 int32
	_ = v2212
	var v2213 int32
	_ = v2213
	var v2214 int32
	_ = v2214
	var v2218 int32
	_ = v2218
	var v2219 int32
	_ = v2219
	var v2225 int32
	_ = v2225
	var v2231 int32
	_ = v2231
	var v2234 int32
	_ = v2234
	var v2235 int32
	_ = v2235
	var v2236 int32
	_ = v2236
	var v2240 int32
	_ = v2240
	var v2241 int32
	_ = v2241
	var v2242 int32
	_ = v2242
	var v2243 int32
	_ = v2243
	var v2244 int32
	_ = v2244
	var v2248 int32
	_ = v2248
	var v2249 int32
	_ = v2249
	var v2250 int32
	_ = v2250
	var v2253 int32
	_ = v2253
	var v2254 int32
	_ = v2254
	var v2258 int32
	_ = v2258
	var v2262 int32
	_ = v2262
	var v2264 int32
	_ = v2264
	var v2266 int32
	_ = v2266
	var v2268 int32
	_ = v2268
	var v2270 int32
	_ = v2270
	var v2271 int32
	_ = v2271
	var v2275 int32
	_ = v2275
	var v2278 int32
	_ = v2278
	var v2281 int32
	_ = v2281
	var v2282 int32
	_ = v2282
	var v2283 int32
	_ = v2283
	var v2286 int32
	_ = v2286
	var v2287 int32
	_ = v2287
	var v2292 int32
	_ = v2292
	var v2293 int32
	_ = v2293
	var v2294 int32
	_ = v2294
	var v2296 int32
	_ = v2296
	var v2297 int32
	_ = v2297
	var v2301 int32
	_ = v2301
	var v2303 int32
	_ = v2303
	var v2307 int32
	_ = v2307
	var v2310 int32
	_ = v2310
	var v2312 int32
	_ = v2312
	var v2314 int32
	_ = v2314
	var v2318 int32
	_ = v2318
	var v2325 int32
	_ = v2325
	var v2329 int32
	_ = v2329
	var v2332 int32
	_ = v2332
	var v2334 int32
	_ = v2334
	var v2336 int32
	_ = v2336
	var v2340 int32
	_ = v2340
	var v2342 int32
	_ = v2342
	var v2345 int32
	_ = v2345
	var v2347 int32
	_ = v2347
	var v2349 int32
	_ = v2349
	var v2358 int32
	_ = v2358
	var v2361 int32
	_ = v2361
	var v2363 int32
	_ = v2363
	var v2366 int32
	_ = v2366
	var v2367 int32
	_ = v2367
	var v2371 int32
	_ = v2371
	var v2385 int32
	_ = v2385
	var v2386 int32
	_ = v2386
	var v2391 int32
	_ = v2391
	var v2393 int32
	_ = v2393
	var v2394 int32
	_ = v2394
	var v2395 int32
	_ = v2395
	var v2396 int32
	_ = v2396
	var v2403 int32
	_ = v2403
	var v2406 int32
	_ = v2406
	var v2411 int32
	_ = v2411
	var v2420 int32
	_ = v2420
	var v2424 int32
	_ = v2424
	var v2430 int32
	_ = v2430
	var v2434 int32
	_ = v2434
	var v2441 int32
	_ = v2441
	var v2444 int32
	_ = v2444
	var v2454 int32
	_ = v2454
	var v2455 int32
	_ = v2455
	var v2456 int32
	_ = v2456
	var v2462 int32
	_ = v2462
	var v2465 int32
	_ = v2465
	var v2466 int32
	_ = v2466
	var v2469 int32
	_ = v2469
	var v2474 int32
	_ = v2474
	var v2486 int32
	_ = v2486
	var v2489 int32
	_ = v2489
	var v2492 int32
	_ = v2492
	var v2494 int32
	_ = v2494
	var v2502 int32
	_ = v2502
	var v2505 int32
	_ = v2505
	var v2524 int32
	_ = v2524
	var v2542 int32
	_ = v2542
	var v2545 int32
	_ = v2545
	var v2547 int32
	_ = v2547
	var v2549 int32
	_ = v2549
	var v2553 int32
	_ = v2553
	var v2554 int32
	_ = v2554
	var v2555 int32
	_ = v2555
	var v2556 int32
	_ = v2556
	var v2558 int32
	_ = v2558
	var v2560 int32
	_ = v2560
	var v2565 int32
	_ = v2565
	var v2569 int32
	_ = v2569
	var v2571 int32
	_ = v2571
	var v2572 int32
	_ = v2572
	var v2575 int32
	_ = v2575
	var v2589 int32
	_ = v2589
	var v2593 int32
	_ = v2593
	var v2594 int32
	_ = v2594
	var v2595, v2595__h uint64
	_, _ = v2595, v2595__h
	var v2601 int32
	_ = v2601
	var v2604 int32
	_ = v2604
	var v2605 int32
	_ = v2605
	var v2609 int32
	_ = v2609
	var v2610 int32
	_ = v2610
	var v2614 int32
	_ = v2614
	var v2616 int32
	_ = v2616
	var v2620 int32
	_ = v2620
	var v2621 int32
	_ = v2621
	var v2625 int32
	_ = v2625
	var v2627 int32
	_ = v2627
	var v2631 int32
	_ = v2631
	var v2634 int32
	_ = v2634
	v3 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(1456)
	m.G0 = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1452, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1444, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1440, 4))) = v3
	if l0 == v3 {
		v2634 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v15 + int32(1456)
	return v2634
L2:
	;
	if l1 < int32(0) {
		v2634 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v27 = F_wolfSSL_X509_get_ext_count(m, l0)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	if v27 < l1 {
		v2634 = v3
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v33 = F_wolfSSL_Malloc(m, int32(132))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	if v33 == int32(0) {
		v2634 = v3
		goto L1
	} else {
		goto L8
	}
L8:
	;
	base.MemoryFill(m, v33, int32(0), int32(132))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	if v40 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v46 = v15 + int32(16)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 4)))
	v48 = int32(0)
	v49, v49__h = 0x0, 0x0
	if v46 != 0 {
		goto L16
	} else {
		goto L17
	}
L10:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	if v41 != 0 {
		goto L9
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	F_wolfSSL_X509_EXTENSION_free(m, v33)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L4
	} else {
		goto L14
	}
L13:
	;
	goto L12
L14:
	;
	v2634 = v3
	goto L1
L15:
	;
	v87 = int32(0)
	v89 = F_ParseCert(m, v15+int32(16), int32(6), v87, v87)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L4
	} else {
		goto L19
	}
L16:
	;
	v50 = int32(0)
	base.MemoryFill(m, v46, v50, int32(1420))
	v53, v53__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v46, int32(1272), v53, v53__h)
	v56 = int32(12)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1148, 1))) = uint8(v56)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1136, 1))) = uint8(v56)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1124, 1))) = uint8(v56)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1112, 1))) = uint8(v56)
	v64 = int32(19)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1100, 1))) = uint8(v64)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1088, 1))) = uint8(v56)
	v68 = int32(127)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1006, 2))) = uint16(v68)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 856, 4))) = v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 852, 4))) = v47
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 844, 4))) = v41
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 116, 1))) = uint8(v56)
	base.Simd_p_v128_store(m, v46, int32(1256), v49, v49__h)
	base.Simd_p_v128_store(m, v46, int32(1288), v49, v49__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1304, 4))) = v50
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1252, 4))) = v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1276, 4))) = int32(-2)
	goto L18
L17:
	;
	goto L18
L18:
	;
	goto L15
L19:
	;
	if v89 < int32(0) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	F_wolfSSL_X509_EXTENSION_free(m, v33)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L4
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 912, 4)))
	if v99 != 0 {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	F_FreeDecodedCert(m, v15+int32(16))
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L4
	} else {
		goto L24
	}
L24:
	;
	v2634 = v3
	goto L1
L25:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1444, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1444, 4))) = v108 + int32(1)
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+v99)), 0, 1))))
	if v113 != int32(163) {
		goto L32
	} else {
		goto L33
	}
L26:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 916, 4)))
	if v100 != 0 {
		goto L25
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	F_wolfSSL_X509_EXTENSION_free(m, v33)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L4
	} else {
		goto L30
	}
L29:
	;
	goto L28
L30:
	;
	F_FreeDecodedCert(m, v15+int32(16))
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L4
	} else {
		goto L31
	}
L31:
	;
	v2634 = v3
	goto L1
L32:
	;
	F_wolfSSL_X509_EXTENSION_free(m, v33)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L4
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v124 = v15 + int32(1444)
	v126 = v15 + int32(1452)
	v127 = int32(0)
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4))) = v127
	v138 = int32(-132)
	v140 = v135 + int32(1)
	if base.Ui32(v100) < base.Ui32(v140) {
		v301 = v138
		goto L38
	} else {
		goto L39
	}
L35:
	;
	F_FreeDecodedCert(m, v15+int32(16))
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L4
	} else {
		goto L36
	}
L36:
	;
	v2634 = int32(0)
	goto L1
L37:
	;
	if v319 < int32(0) {
		goto L74
	} else {
		goto L75
	}
L38:
	;
	v319 = v301
	goto L37
L39:
	;
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v135)), 0, 1))))
	v144 = base.I32_extend8_s(v143)
	if int32(0) <= v144 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	if base.Ui32(v100) < base.Ui32(v279+v282) {
		v301 = int32(-132)
		goto L38
	} else {
		goto L70
	}
L41:
	;
	v279 = v143
	v282 = v140
	goto L40
L42:
	;
	goto L43
L43:
	;
	v148 = v143 & int32(127)
	if v144 != int32(-128) {
		goto L47
	} else {
		goto L48
	}
L44:
	;
	v271 = int32(-140)
	if v263 < int32(0) {
		v301 = v271
		goto L38
	} else {
		goto L68
	}
L45:
	;
	v172 = int32(3)
	v173 = v143 & v172
	if base.Ui32(v172) <= base.Ui32(v148-int32(1)) {
		goto L58
	} else {
		goto L59
	}
L46:
	;
	v168 = v135 + int32(2)
	if base.Ui32(v100) < base.Ui32(v168) {
		v301 = v138
		goto L38
	} else {
		goto L56
	}
L47:
	;
	if v148 == int32(1) {
		goto L46
	} else {
		goto L50
	}
L48:
	;
	v162 = v127
	goto L49
L49:
	;
	v163 = v140 + v148
	if base.Ui32(v100) < base.Ui32(v163) {
		v301 = v138
		goto L38
	} else {
		goto L54
	}
L50:
	;
	if base.Ui32(int32(4)) < base.Ui32(v148) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v319 = int32(-140)
	goto L37
L52:
	;
	goto L53
L53:
	;
	v162 = int32(1) << (uint(v148<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L49
L54:
	;
	if v148 != 0 {
		v170 = v162
		v171 = v163
		goto L45
	} else {
		goto L55
	}
L55:
	;
	v263 = int32(0)
	v266 = v140
	v269 = v162
	goto L44
L56:
	;
	v170 = int32(128)
	v171 = v168
	goto L45
L57:
	;
	v263 = v251
	v266 = v171
	v269 = v170
	goto L44
L58:
	;
	v180 = v143 & int32(124)
	v183 = v135 + v180 + int32(1)
	v188 = v180
	goto L61
L59:
	;
	v218 = int32(0)
	v221 = v140
	goto L60
L60:
	;
	v231 = v218
	v232 = v99 + v221
	v233 = v173
	goto L65
L61:
	;
	v197 = v188 - int32(4)
	if v197 != 0 {
		v188 = v197
		goto L61
	} else {
		goto L63
	}
L62:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v183-int32(4))), 0, 4)))
	v207 = int32(8)
	v211 = int32(base.Ui32((v201^base.I32_rotr(v201, int32(16)))&int32(-16711936))>>(uint(v207)%32)) ^ base.I32_rotr(v201, v207)
	if v173 == int32(0) {
		v251 = v211
		goto L57
	} else {
		goto L64
	}
L63:
	;
	goto L62
L64:
	;
	v218 = v211
	v221 = v183
	goto L60
L65:
	;
	v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 1))))
	v242 = v239 | v231<<(uint(int32(8))%32)
	v243 = int32(1)
	v246 = v233 - v243
	if v246 != 0 {
		v231 = v242
		v232 = v232 + v243
		v233 = v246
		goto L65
	} else {
		goto L67
	}
L66:
	;
	v251 = v242
	goto L57
L67:
	;
	goto L66
L68:
	;
	if base.Ui32(v263) < base.Ui32(v269) {
		v301 = v271
		goto L38
	} else {
		goto L69
	}
L69:
	;
	v279 = v263
	v282 = v266
	goto L40
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4))) = v282
	if v279 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v319 = int32(0)
	goto L37
L72:
	;
	goto L73
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4))) = v279
	v301 = v279
	goto L38
L74:
	;
	F_wolfSSL_X509_EXTENSION_free(m, v33)
	mBase = m.M
	v323 = m.ExcPending
	if v323 != 0 {
		goto L4
	} else {
		goto L77
	}
L75:
	;
	goto L76
L76:
	;
	v329 = int32(0)
	v331 = v15 + int32(1444)
	v343 = int32(-140)
	if v99 == v329 {
		v521 = v343
		goto L81
	} else {
		goto L82
	}
L77:
	;
	F_FreeDecodedCert(m, v15+int32(16))
	mBase = m.M
	v327 = m.ExcPending
	if v327 != 0 {
		goto L4
	} else {
		goto L78
	}
L78:
	;
	v2634 = int32(0)
	goto L1
L79:
	;
	v2621 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v2621
	F_wolfSSL_Free(m, v2140)
	mBase = m.M
	v2625 = m.ExcPending
	if v2625 != 0 {
		goto L4
	} else {
		goto L692
	}
L80:
	;
	if int32(0) <= v521 {
		goto L115
	} else {
		goto L116
	}
L81:
	;
	goto L80
L82:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4)))
	v348 = v346 + int32(1)
	if base.Ui32(v100) < base.Ui32(v348) {
		v521 = v343
		goto L81
	} else {
		goto L83
	}
L83:
	;
	v351 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v346)), 0, 1))))
	if v351 != int32(48) {
		v521 = v343
		goto L81
	} else {
		goto L84
	}
L84:
	;
	v355 = v346 + int32(2)
	if base.Ui32(v100) < base.Ui32(v355) {
		v521 = v343
		goto L81
	} else {
		goto L85
	}
L85:
	;
	v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v348)), 0, 1))))
	v359 = base.I32_extend8_s(v358)
	if int32(0) <= v359 {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	if base.Ui32(v100) < base.Ui32(v497+v499) {
		v521 = v343
		goto L81
	} else {
		goto L114
	}
L87:
	;
	v497 = v358
	v499 = v355
	goto L86
L88:
	;
	goto L89
L89:
	;
	v363 = v358 & int32(127)
	if v359 != int32(-128) {
		goto L93
	} else {
		goto L94
	}
L90:
	;
	if v481 < int32(0) {
		v521 = v343
		goto L81
	} else {
		goto L112
	}
L91:
	;
	v386 = int32(3)
	v387 = v358 & v386
	if base.Ui32(v386) <= base.Ui32(v363-int32(1)) {
		goto L102
	} else {
		goto L103
	}
L92:
	;
	v382 = v346 + int32(3)
	if base.Ui32(v100) < base.Ui32(v382) {
		v521 = v343
		goto L81
	} else {
		goto L100
	}
L93:
	;
	if v363 == int32(1) {
		goto L92
	} else {
		goto L96
	}
L94:
	;
	v376 = v329
	goto L95
L95:
	;
	v377 = v355 + v363
	if base.Ui32(v100) < base.Ui32(v377) {
		v521 = v343
		goto L81
	} else {
		goto L98
	}
L96:
	;
	if base.Ui32(int32(4)) < base.Ui32(v363) {
		v521 = v343
		goto L81
	} else {
		goto L97
	}
L97:
	;
	v376 = int32(1) << (uint(v363<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L95
L98:
	;
	if v363 != 0 {
		v384 = v376
		v385 = v377
		goto L91
	} else {
		goto L99
	}
L99:
	;
	v481 = int32(0)
	v483 = v355
	v486 = v376
	goto L90
L100:
	;
	v384 = int32(128)
	v385 = v382
	goto L91
L101:
	;
	v481 = v468
	v483 = v385
	v486 = v384
	goto L90
L102:
	;
	v394 = v358 & int32(124)
	v397 = v346 + v394 + int32(2)
	v402 = v394
	goto L105
L103:
	;
	v433 = int32(0)
	v435 = v355
	goto L104
L104:
	;
	v443 = v99 + v435
	v447 = v433
	v453 = v387
	goto L109
L105:
	;
	v412 = v402 - int32(4)
	if v412 != 0 {
		v402 = v412
		goto L105
	} else {
		goto L107
	}
L106:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v397-int32(4))), 0, 4)))
	v422 = int32(8)
	v426 = int32(base.Ui32((v416^base.I32_rotr(v416, int32(16)))&int32(-16711936))>>(uint(v422)%32)) ^ base.I32_rotr(v416, v422)
	if v387 == int32(0) {
		v468 = v426
		goto L101
	} else {
		goto L108
	}
L107:
	;
	goto L106
L108:
	;
	v433 = v426
	v435 = v397
	goto L104
L109:
	;
	v456 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 0, 1))))
	v459 = v456 | v447<<(uint(int32(8))%32)
	v460 = int32(1)
	v463 = v453 - v460
	if v463 != 0 {
		v443 = v443 + v460
		v447 = v459
		v453 = v463
		goto L109
	} else {
		goto L111
	}
L110:
	;
	v468 = v459
	goto L101
L111:
	;
	goto L110
L112:
	;
	if base.Ui32(v481) < base.Ui32(v486) {
		v521 = v343
		goto L81
	} else {
		goto L113
	}
L113:
	;
	v497 = v481
	v499 = v483
	goto L86
L114:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(1452))), 0, 4))) = v497
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4))) = v499
	v521 = v497
	goto L81
L115:
	;
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1444, 4)))
	if base.Ui32(v100) <= base.Ui32(v525) {
		goto L118
	} else {
		goto L119
	}
L116:
	;
	goto L117
L117:
	;
	F_wolfSSL_X509_EXTENSION_free(m, v33)
	mBase = m.M
	v2616 = m.ExcPending
	if v2616 != 0 {
		goto L4
	} else {
		goto L690
	}
L118:
	;
	v2589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v2589 == int32(0) {
		goto L676
	} else {
		goto L677
	}
L119:
	;
	v533 = v3
	goto L120
L120:
	;
	v539 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1448, 4))) = v539
	v542 = v15 + int32(1444)
	v554 = int32(-140)
	if v99 == v539 {
		v732 = v554
		goto L123
	} else {
		goto L124
	}
L121:
	;
	v877 = int32(0)
	if l0 == v877 {
		v936 = v877
		goto L213
	} else {
		goto L214
	}
L122:
	;
	if v732 < int32(0) {
		goto L157
	} else {
		goto L158
	}
L123:
	;
	goto L122
L124:
	;
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 0, 4)))
	v559 = v557 + int32(1)
	if base.Ui32(v100) < base.Ui32(v559) {
		v732 = v554
		goto L123
	} else {
		goto L125
	}
L125:
	;
	v562 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v557)), 0, 1))))
	if v562 != int32(48) {
		v732 = v554
		goto L123
	} else {
		goto L126
	}
L126:
	;
	v566 = v557 + int32(2)
	if base.Ui32(v100) < base.Ui32(v566) {
		v732 = v554
		goto L123
	} else {
		goto L127
	}
L127:
	;
	v569 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v559)), 0, 1))))
	v570 = base.I32_extend8_s(v569)
	if int32(0) <= v570 {
		goto L129
	} else {
		goto L130
	}
L128:
	;
	if base.Ui32(v100) < base.Ui32(v708+v710) {
		v732 = v554
		goto L123
	} else {
		goto L156
	}
L129:
	;
	v708 = v569
	v710 = v566
	goto L128
L130:
	;
	goto L131
L131:
	;
	v574 = v569 & int32(127)
	if v570 != int32(-128) {
		goto L135
	} else {
		goto L136
	}
L132:
	;
	if v692 < int32(0) {
		v732 = v554
		goto L123
	} else {
		goto L154
	}
L133:
	;
	v597 = int32(3)
	v598 = v569 & v597
	if base.Ui32(v597) <= base.Ui32(v574-int32(1)) {
		goto L144
	} else {
		goto L145
	}
L134:
	;
	v593 = v557 + int32(3)
	if base.Ui32(v100) < base.Ui32(v593) {
		v732 = v554
		goto L123
	} else {
		goto L142
	}
L135:
	;
	if v574 == int32(1) {
		goto L134
	} else {
		goto L138
	}
L136:
	;
	v587 = v539
	goto L137
L137:
	;
	v588 = v566 + v574
	if base.Ui32(v100) < base.Ui32(v588) {
		v732 = v554
		goto L123
	} else {
		goto L140
	}
L138:
	;
	if base.Ui32(int32(4)) < base.Ui32(v574) {
		v732 = v554
		goto L123
	} else {
		goto L139
	}
L139:
	;
	v587 = int32(1) << (uint(v574<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L137
L140:
	;
	if v574 != 0 {
		v595 = v587
		v596 = v588
		goto L133
	} else {
		goto L141
	}
L141:
	;
	v692 = int32(0)
	v694 = v566
	v697 = v587
	goto L132
L142:
	;
	v595 = int32(128)
	v596 = v593
	goto L133
L143:
	;
	v692 = v679
	v694 = v596
	v697 = v595
	goto L132
L144:
	;
	v605 = v569 & int32(124)
	v608 = v557 + v605 + int32(2)
	v613 = v605
	goto L147
L145:
	;
	v644 = int32(0)
	v646 = v566
	goto L146
L146:
	;
	v654 = v99 + v646
	v658 = v644
	v664 = v598
	goto L151
L147:
	;
	v623 = v613 - int32(4)
	if v623 != 0 {
		v613 = v623
		goto L147
	} else {
		goto L149
	}
L148:
	;
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v608-int32(4))), 0, 4)))
	v633 = int32(8)
	v637 = int32(base.Ui32((v627^base.I32_rotr(v627, int32(16)))&int32(-16711936))>>(uint(v633)%32)) ^ base.I32_rotr(v627, v633)
	if v598 == int32(0) {
		v679 = v637
		goto L143
	} else {
		goto L150
	}
L149:
	;
	goto L148
L150:
	;
	v644 = v637
	v646 = v608
	goto L146
L151:
	;
	v667 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 0, 1))))
	v670 = v667 | v658<<(uint(int32(8))%32)
	v671 = int32(1)
	v674 = v664 - v671
	if v674 != 0 {
		v654 = v654 + v671
		v658 = v670
		v664 = v674
		goto L151
	} else {
		goto L153
	}
L152:
	;
	v679 = v670
	goto L143
L153:
	;
	goto L152
L154:
	;
	if base.Ui32(v692) < base.Ui32(v697) {
		v732 = v554
		goto L123
	} else {
		goto L155
	}
L155:
	;
	v708 = v692
	v710 = v694
	goto L128
L156:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(1452))), 0, 4))) = v708
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 0, 4))) = v710
	v732 = v708
	goto L123
L157:
	;
	F_wolfSSL_X509_EXTENSION_free(m, v33)
	mBase = m.M
	v737 = m.ExcPending
	if v737 != 0 {
		goto L4
	} else {
		goto L160
	}
L158:
	;
	goto L159
L159:
	;
	v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1444, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1440, 4))) = v743
	v750 = int32(0)
	v751 = m.G0
	v753 = v751 - int32(32)
	m.G0 = v753
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v753)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v753)), 24, 4))) = v750
	v759, v759__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v753, v750, v759, v759__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v753)), 16, 4))) = int32(6)
	v766 = F_GetASN_Items(m, int32(15938354), v753, int32(1), v750, v99, v15+int32(1444), v100)
	mBase = m.M
	if v766 == v750 {
		goto L163
	} else {
		goto L164
	}
L160:
	;
	F_FreeDecodedCert(m, v15+int32(16))
	mBase = m.M
	v741 = m.ExcPending
	if v741 != 0 {
		goto L4
	} else {
		goto L161
	}
L161:
	;
	v2634 = int32(0)
	goto L1
L162:
	;
	if v766 < int32(0) {
		goto L166
	} else {
		goto L167
	}
L163:
	;
	v769 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v753)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(1448))), 0, 4))) = v769
	goto L165
L164:
	;
	goto L165
L165:
	;
	m.G0 = v753 + int32(32)
	goto L162
L166:
	;
	F_wolfSSL_X509_EXTENSION_free(m, v33)
	mBase = m.M
	v777 = m.ExcPending
	if v777 != 0 {
		goto L4
	} else {
		goto L169
	}
L167:
	;
	goto L168
L168:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1444, 4))) = v743
	v784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1448, 4)))
	if v784 <= int32(2145394089) {
		goto L173
	} else {
		goto L174
	}
L169:
	;
	F_FreeDecodedCert(m, v15+int32(16))
	mBase = m.M
	v781 = m.ExcPending
	if v781 != 0 {
		goto L4
	} else {
		goto L170
	}
L170:
	;
	v2634 = int32(0)
	goto L1
L171:
	;
	if l1 != v533 {
		goto L208
	} else {
		goto L209
	}
L172:
	;
	v817 = int32(0)
	goto L197
L173:
	;
	if v784 <= int32(2145000873) {
		goto L176
	} else {
		goto L177
	}
L174:
	;
	goto L175
L175:
	;
	if v784 <= int32(2146311593) {
		goto L184
	} else {
		goto L185
	}
L176:
	;
	if v784 == int32(67109166) {
		v860 = v784
		goto L171
	} else {
		goto L179
	}
L177:
	;
	goto L178
L178:
	;
	if v784 == int32(2145000874) {
		v860 = v784
		goto L171
	} else {
		goto L181
	}
L179:
	;
	if v784 != int32(2143886762) {
		goto L172
	} else {
		goto L180
	}
L180:
	;
	v860 = v784
	goto L171
L181:
	;
	if v784 == int32(2145131946) {
		v860 = v784
		goto L171
	} else {
		goto L182
	}
L182:
	;
	if v784 != int32(2145328554) {
		goto L172
	} else {
		goto L183
	}
L183:
	;
	v860 = v784
	goto L171
L184:
	;
	if v784 == int32(2145394090) {
		v860 = v784
		goto L171
	} else {
		goto L187
	}
L185:
	;
	goto L186
L186:
	;
	if v784 == int32(2146311594) {
		v860 = v784
		goto L171
	} else {
		goto L190
	}
L187:
	;
	if v784 == int32(2145459626) {
		v860 = v784
		goto L171
	} else {
		goto L188
	}
L188:
	;
	if v784 != int32(2146180522) {
		goto L172
	} else {
		goto L189
	}
L189:
	;
	v860 = v784
	goto L171
L190:
	;
	if v784 == int32(2146442666) {
		v860 = v784
		goto L171
	} else {
		goto L191
	}
L191:
	;
	if v784 == int32(2146508202) {
		v860 = v784
		goto L171
	} else {
		goto L192
	}
L192:
	;
	goto L172
L193:
	;
	v856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v855)), 0, 4)))
	v860 = v856
	goto L171
L194:
	;
	v855 = v817 + int32(18527236)
	goto L193
L195:
	;
	v855 = v817 + int32(18527256)
	goto L193
L196:
	;
	v855 = v817 + int32(18527276)
	goto L193
L197:
	;
	v828 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817+int32(18527220))), 0, 4)))
	if v784 != v828 {
		goto L199
	} else {
		goto L200
	}
L198:
	;
	v855 = v817 + int32(18527216)
	goto L193
L199:
	;
	if v817 == int32(2160) {
		goto L202
	} else {
		goto L203
	}
L200:
	;
	goto L201
L201:
	;
	goto L198
L202:
	;
	v860 = int32(-1)
	goto L171
L203:
	;
	goto L204
L204:
	;
	v835 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817+int32(18527240))), 0, 4)))
	if v835 == v784 {
		goto L194
	} else {
		goto L205
	}
L205:
	;
	v839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817+int32(18527260))), 0, 4)))
	if v839 == v784 {
		goto L195
	} else {
		goto L206
	}
L206:
	;
	v843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817+int32(18527280))), 0, 4)))
	if v843 == v784 {
		goto L196
	} else {
		goto L207
	}
L207:
	;
	v817 = v817 + int32(80)
	goto L197
L208:
	;
	v872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1452, 4)))
	v873 = v872 + v743
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1444, 4))) = v873
	if base.Ui32(v873) < base.Ui32(v100) {
		v533 = v533 + int32(1)
		goto L120
	} else {
		goto L211
	}
L209:
	;
	goto L210
L210:
	;
	goto L121
L211:
	;
	goto L118
L212:
	;
	v940 = int32(-2160)
	goto L243
L213:
	;
	v938 = v936
	goto L212
L214:
	;
	if v860 <= int32(2146180521) {
		goto L218
	} else {
		goto L219
	}
L215:
	;
	v931 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	v936 = int32(base.Ui32(v931)>>(uint(int32(2))%32)) & int32(1)
	goto L213
L216:
	;
	v926 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	v938 = int32(base.Ui32(v926)>>(uint(int32(4))%32)) & int32(1)
	goto L212
L217:
	;
	v923 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	v938 = int32(base.Ui32(v923) >> (uint(int32(15)) % 32))
	goto L212
L218:
	;
	if v860 <= int32(2145131945) {
		goto L221
	} else {
		goto L222
	}
L219:
	;
	goto L220
L220:
	;
	if v860 <= int32(2146442665) {
		goto L229
	} else {
		goto L230
	}
L221:
	;
	if v860 == int32(67109166) {
		goto L215
	} else {
		goto L224
	}
L222:
	;
	goto L223
L223:
	;
	if v860 == int32(2145131946) {
		goto L217
	} else {
		goto L226
	}
L224:
	;
	if v860 != int32(2145000874) {
		v936 = v877
		goto L213
	} else {
		goto L225
	}
L225:
	;
	v888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	v938 = base.B2i32(v888 != int32(0))
	goto L212
L226:
	;
	if v860 != int32(2145394090) {
		v936 = v877
		goto L213
	} else {
		goto L227
	}
L227:
	;
	v895 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	v938 = v895 & int32(1)
	goto L212
L228:
	;
	v918 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	v938 = int32(base.Ui32(v918)>>(uint(int32(10))%32)) & int32(1)
	goto L212
L229:
	;
	if v860 == int32(2146180522) {
		goto L228
	} else {
		goto L232
	}
L230:
	;
	goto L231
L231:
	;
	if v860 == int32(2146442666) {
		goto L216
	} else {
		goto L234
	}
L232:
	;
	if v860 != int32(2146311594) {
		v936 = v877
		goto L213
	} else {
		goto L233
	}
L233:
	;
	v904 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	v938 = int32(base.Ui32(v904)>>(uint(int32(13))%32)) & int32(1)
	goto L212
L234:
	;
	if v860 != int32(2146508202) {
		v936 = v877
		goto L213
	} else {
		goto L235
	}
L235:
	;
	v913 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	v938 = int32(base.Ui32(v913)>>(uint(int32(7))%32)) & int32(1)
	goto L212
L236:
	;
	if v1002 != int32(67109166) {
		goto L263
	} else {
		goto L264
	}
L237:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v998)), 56, 4))) = v860
	v1002 = v999
	goto L236
L238:
	;
	v995 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	if v995 == int32(0) {
		v1002 = v784
		goto L236
	} else {
		goto L259
	}
L239:
	;
	v980 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v979)), 16, 4)))
	if v980 == int32(0) {
		goto L238
	} else {
		goto L252
	}
L240:
	;
	v979 = v940 + int32(18529376)
	goto L239
L241:
	;
	v979 = v940 + int32(18529396)
	goto L239
L242:
	;
	v979 = v940 + int32(18529416)
	goto L239
L243:
	;
	v953 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v940+int32(18529376))), 0, 4)))
	if v953 == v860 {
		goto L240
	} else {
		goto L245
	}
L244:
	;
	v979 = v940 + int32(18529436)
	goto L239
L245:
	;
	if v940 == int32(0) {
		goto L238
	} else {
		goto L246
	}
L246:
	;
	v959 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v940+int32(18529396))), 0, 4)))
	if v959 == v860 {
		goto L241
	} else {
		goto L247
	}
L247:
	;
	v963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v940+int32(18529416))), 0, 4)))
	if v963 == v860 {
		goto L242
	} else {
		goto L248
	}
L248:
	;
	v967 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v940+int32(18529436))), 0, 4)))
	if v860 != v967 {
		goto L249
	} else {
		goto L250
	}
L249:
	;
	v940 = v940 + int32(80)
	goto L243
L250:
	;
	goto L251
L251:
	;
	goto L244
L252:
	;
	v983 = int32(0)
	v985 = F_wolfSSL_OBJ_nid2obj_ex(m, v860, v983)
	mBase = m.M
	v986 = m.ExcPending
	if v986 != 0 {
		goto L4
	} else {
		goto L253
	}
L253:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v985
	if v985 != 0 {
		goto L254
	} else {
		goto L255
	}
L254:
	;
	v988 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1448, 4)))
	v998 = v985
	v999 = v988
	goto L237
L255:
	;
	goto L256
L256:
	;
	F_wolfSSL_X509_EXTENSION_free(m, v33)
	mBase = m.M
	v990 = m.ExcPending
	if v990 != 0 {
		goto L4
	} else {
		goto L257
	}
L257:
	;
	F_FreeDecodedCert(m, v15+int32(16))
	mBase = m.M
	v994 = m.ExcPending
	if v994 != 0 {
		goto L4
	} else {
		goto L258
	}
L258:
	;
	v2634 = v983
	goto L1
L259:
	;
	v998 = v995
	v999 = v784
	goto L237
L260:
	;
	v2126 = F_GetASNHeader_ex(m, v99, int32(6), v15+int32(1444), v15+int32(1452), v100)
	mBase = m.M
	goto L548
L261:
	;
	v2100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1016)), 36, 4))) = v2100
	v2102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2102)), 68, 4))) = v1016
	v2104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v2105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 161, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2104)), 64, 4))) = v2105 & int32(1)
	goto L260
L262:
	;
	if v938 == int32(0) {
		goto L260
	} else {
		goto L400
	}
L263:
	;
	if v1002 == int32(2146311594) {
		goto L262
	} else {
		goto L266
	}
L264:
	;
	goto L265
L265:
	;
	if v938 == int32(0) {
		goto L260
	} else {
		goto L361
	}
L266:
	;
	if v1002 != int32(2146180522) {
		goto L260
	} else {
		goto L267
	}
L267:
	;
	v1009 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1444, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v1009
	v1011 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v1011
	if v938 == v1011 {
		goto L260
	} else {
		goto L268
	}
L268:
	;
	v1016 = F_wolfSSL_Malloc(m, int32(44))
	mBase = m.M
	v1017 = m.ExcPending
	if v1017 != 0 {
		goto L4
	} else {
		goto L269
	}
L269:
	;
	if v1016 != 0 {
		goto L270
	} else {
		goto L271
	}
L270:
	;
	v1018, v1018__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1016, int32(16), v1018, v1018__h)
	v1021 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1016)), 40, 4))) = v1021
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1016)), 32, 8))) = int64(0)
	base.Simd_p_v128_store(m, v1016, v1021, v1018, v1018__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1016)), 28, 4))) = int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1016)), 24, 4))) = v1016
	goto L272
L271:
	;
	goto L272
L272:
	;
	v1036 = int32(0)
	v1037 = m.G0
	v1039 = v1037 - int32(32)
	m.G0 = v1039
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1039)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1039)), 24, 4))) = v1036
	v1045, v1045__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1039, v1036, v1045, v1045__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1039)), 16, 4))) = int32(6)
	v1052 = F_GetASN_Items(m, int32(15938354), v1039, int32(1), v1036, v99, v15+int32(12), v100)
	mBase = m.M
	if v1052 == v1036 {
		goto L275
	} else {
		goto L276
	}
L273:
	;
	F_wolfSSL_X509_EXTENSION_free(m, v33)
	mBase = m.M
	v1479 = m.ExcPending
	if v1479 != 0 {
		goto L4
	} else {
		goto L359
	}
L274:
	;
	if v1052 != 0 {
		goto L273
	} else {
		goto L278
	}
L275:
	;
	v1055 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1039)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(8))), 0, 4))) = v1055
	goto L277
L276:
	;
	goto L277
L277:
	;
	m.G0 = v1039 + int32(32)
	goto L274
L278:
	;
	v1060 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	if base.Ui32(v100) <= base.Ui32(v1060) {
		goto L279
	} else {
		goto L280
	}
L279:
	;
	v1274 = v15 + int32(12)
	v1277 = int32(0)
	v1286 = int32(-140)
	if v99 == v1277 {
		v1464 = v1286
		goto L321
	} else {
		goto L322
	}
L280:
	;
	v1063 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060+v99)), 0, 1))))
	if v1063 != int32(1) {
		goto L279
	} else {
		goto L281
	}
L281:
	;
	v1066 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v1060 + v1066
	v1070 = v15 + int32(12)
	v1072 = v15 + int32(4)
	v1073 = int32(0)
	v1081 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1072)), 0, 4))) = v1073
	v1084 = int32(-132)
	v1086 = v1081 + v1066
	if base.Ui32(v100) < base.Ui32(v1086) {
		v1247 = v1084
		goto L283
	} else {
		goto L284
	}
L282:
	;
	v1266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v1267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v1266 + v1267
	if v1265 < int32(0) {
		goto L273
	} else {
		goto L319
	}
L283:
	;
	v1265 = v1247
	goto L282
L284:
	;
	v1089 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v1081)), 0, 1))))
	v1090 = base.I32_extend8_s(v1089)
	if int32(0) <= v1090 {
		goto L286
	} else {
		goto L287
	}
L285:
	;
	if base.Ui32(v100) < base.Ui32(v1225+v1228) {
		v1247 = int32(-132)
		goto L283
	} else {
		goto L315
	}
L286:
	;
	v1225 = v1089
	v1228 = v1086
	goto L285
L287:
	;
	goto L288
L288:
	;
	v1094 = v1089 & int32(127)
	if v1090 != int32(-128) {
		goto L292
	} else {
		goto L293
	}
L289:
	;
	v1217 = int32(-140)
	if v1209 < int32(0) {
		v1247 = v1217
		goto L283
	} else {
		goto L313
	}
L290:
	;
	v1118 = int32(3)
	v1119 = v1089 & v1118
	if base.Ui32(v1118) <= base.Ui32(v1094-int32(1)) {
		goto L303
	} else {
		goto L304
	}
L291:
	;
	v1114 = v1081 + int32(2)
	if base.Ui32(v100) < base.Ui32(v1114) {
		v1247 = v1084
		goto L283
	} else {
		goto L301
	}
L292:
	;
	if v1094 == int32(1) {
		goto L291
	} else {
		goto L295
	}
L293:
	;
	v1108 = v1073
	goto L294
L294:
	;
	v1109 = v1086 + v1094
	if base.Ui32(v100) < base.Ui32(v1109) {
		v1247 = v1084
		goto L283
	} else {
		goto L299
	}
L295:
	;
	if base.Ui32(int32(4)) < base.Ui32(v1094) {
		goto L296
	} else {
		goto L297
	}
L296:
	;
	v1265 = int32(-140)
	goto L282
L297:
	;
	goto L298
L298:
	;
	v1108 = int32(1) << (uint(v1094<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L294
L299:
	;
	if v1094 != 0 {
		v1116 = v1108
		v1117 = v1109
		goto L290
	} else {
		goto L300
	}
L300:
	;
	v1209 = int32(0)
	v1212 = v1086
	v1215 = v1108
	goto L289
L301:
	;
	v1116 = int32(128)
	v1117 = v1114
	goto L290
L302:
	;
	v1209 = v1197
	v1212 = v1117
	v1215 = v1116
	goto L289
L303:
	;
	v1126 = v1089 & int32(124)
	v1129 = v1081 + v1126 + int32(1)
	v1134 = v1126
	goto L306
L304:
	;
	v1164 = int32(0)
	v1167 = v1086
	goto L305
L305:
	;
	v1177 = v1164
	v1178 = v99 + v1167
	v1179 = v1119
	goto L310
L306:
	;
	v1143 = v1134 - int32(4)
	if v1143 != 0 {
		v1134 = v1143
		goto L306
	} else {
		goto L308
	}
L307:
	;
	v1147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v1129-int32(4))), 0, 4)))
	v1153 = int32(8)
	v1157 = int32(base.Ui32((v1147^base.I32_rotr(v1147, int32(16)))&int32(-16711936))>>(uint(v1153)%32)) ^ base.I32_rotr(v1147, v1153)
	if v1119 == int32(0) {
		v1197 = v1157
		goto L302
	} else {
		goto L309
	}
L308:
	;
	goto L307
L309:
	;
	v1164 = v1157
	v1167 = v1129
	goto L305
L310:
	;
	v1185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1178)), 0, 1))))
	v1188 = v1185 | v1177<<(uint(int32(8))%32)
	v1189 = int32(1)
	v1192 = v1179 - v1189
	if v1192 != 0 {
		v1177 = v1188
		v1178 = v1178 + v1189
		v1179 = v1192
		goto L310
	} else {
		goto L312
	}
L311:
	;
	v1197 = v1188
	goto L302
L312:
	;
	goto L311
L313:
	;
	if base.Ui32(v1209) < base.Ui32(v1215) {
		v1247 = v1217
		goto L283
	} else {
		goto L314
	}
L314:
	;
	v1225 = v1209
	v1228 = v1212
	goto L285
L315:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 0, 4))) = v1228
	if v1225 == int32(0) {
		goto L316
	} else {
		goto L317
	}
L316:
	;
	v1265 = int32(0)
	goto L282
L317:
	;
	goto L318
L318:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1072)), 0, 4))) = v1225
	v1247 = v1225
	goto L283
L319:
	;
	goto L279
L320:
	;
	if v1464 <= int32(0) {
		goto L273
	} else {
		goto L355
	}
L321:
	;
	goto L320
L322:
	;
	v1289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1274)), 0, 4)))
	v1291 = v1289 + int32(1)
	if base.Ui32(v100) < base.Ui32(v1291) {
		v1464 = v1286
		goto L321
	} else {
		goto L323
	}
L323:
	;
	v1294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v1289)), 0, 1))))
	if v1294 != int32(4) {
		v1464 = v1286
		goto L321
	} else {
		goto L324
	}
L324:
	;
	v1298 = v1289 + int32(2)
	if base.Ui32(v100) < base.Ui32(v1298) {
		v1464 = v1286
		goto L321
	} else {
		goto L325
	}
L325:
	;
	v1301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v1291)), 0, 1))))
	v1302 = base.I32_extend8_s(v1301)
	if int32(0) <= v1302 {
		goto L327
	} else {
		goto L328
	}
L326:
	;
	if base.Ui32(v100) < base.Ui32(v1440+v1442) {
		v1464 = v1286
		goto L321
	} else {
		goto L354
	}
L327:
	;
	v1440 = v1301
	v1442 = v1298
	goto L326
L328:
	;
	goto L329
L329:
	;
	v1306 = v1301 & int32(127)
	if v1302 != int32(-128) {
		goto L333
	} else {
		goto L334
	}
L330:
	;
	if v1424 < int32(0) {
		v1464 = v1286
		goto L321
	} else {
		goto L352
	}
L331:
	;
	v1329 = int32(3)
	v1330 = v1301 & v1329
	if base.Ui32(v1329) <= base.Ui32(v1306-int32(1)) {
		goto L342
	} else {
		goto L343
	}
L332:
	;
	v1325 = v1289 + int32(3)
	if base.Ui32(v100) < base.Ui32(v1325) {
		v1464 = v1286
		goto L321
	} else {
		goto L340
	}
L333:
	;
	if v1306 == int32(1) {
		goto L332
	} else {
		goto L336
	}
L334:
	;
	v1319 = v1277
	goto L335
L335:
	;
	v1320 = v1298 + v1306
	if base.Ui32(v100) < base.Ui32(v1320) {
		v1464 = v1286
		goto L321
	} else {
		goto L338
	}
L336:
	;
	if base.Ui32(int32(4)) < base.Ui32(v1306) {
		v1464 = v1286
		goto L321
	} else {
		goto L337
	}
L337:
	;
	v1319 = int32(1) << (uint(v1306<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L335
L338:
	;
	if v1306 != 0 {
		v1327 = v1319
		v1328 = v1320
		goto L331
	} else {
		goto L339
	}
L339:
	;
	v1424 = int32(0)
	v1426 = v1298
	v1429 = v1319
	goto L330
L340:
	;
	v1327 = int32(128)
	v1328 = v1325
	goto L331
L341:
	;
	v1424 = v1411
	v1426 = v1328
	v1429 = v1327
	goto L330
L342:
	;
	v1337 = v1301 & int32(124)
	v1340 = v1289 + v1337 + int32(2)
	v1345 = v1337
	goto L345
L343:
	;
	v1376 = int32(0)
	v1378 = v1298
	goto L344
L344:
	;
	v1386 = v99 + v1378
	v1390 = v1376
	v1396 = v1330
	goto L349
L345:
	;
	v1355 = v1345 - int32(4)
	if v1355 != 0 {
		v1345 = v1355
		goto L345
	} else {
		goto L347
	}
L346:
	;
	v1359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v1340-int32(4))), 0, 4)))
	v1365 = int32(8)
	v1369 = int32(base.Ui32((v1359^base.I32_rotr(v1359, int32(16)))&int32(-16711936))>>(uint(v1365)%32)) ^ base.I32_rotr(v1359, v1365)
	if v1330 == int32(0) {
		v1411 = v1369
		goto L341
	} else {
		goto L348
	}
L347:
	;
	goto L346
L348:
	;
	v1376 = v1369
	v1378 = v1340
	goto L344
L349:
	;
	v1399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386)), 0, 1))))
	v1402 = v1399 | v1390<<(uint(int32(8))%32)
	v1403 = int32(1)
	v1406 = v1396 - v1403
	if v1406 != 0 {
		v1386 = v1386 + v1403
		v1390 = v1402
		v1396 = v1406
		goto L349
	} else {
		goto L351
	}
L350:
	;
	v1411 = v1402
	goto L341
L351:
	;
	goto L350
L352:
	;
	if base.Ui32(v1424) < base.Ui32(v1429) {
		v1464 = v1286
		goto L321
	} else {
		goto L353
	}
L353:
	;
	v1440 = v1424
	v1442 = v1426
	goto L326
L354:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(4))), 0, 4))) = v1440
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1274)), 0, 4))) = v1442
	v1464 = v1440
	goto L321
L355:
	;
	v1470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v1472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	v1473 = F_wolfSSL_ASN1_STRING_set(m, v33+int32(8), v99+v1470, v1472)
	mBase = m.M
	v1474 = m.ExcPending
	if v1474 != 0 {
		goto L4
	} else {
		goto L356
	}
L356:
	;
	if v1016 == int32(0) {
		goto L273
	} else {
		goto L357
	}
L357:
	;
	if v1473 != 0 {
		goto L261
	} else {
		goto L358
	}
L358:
	;
	goto L273
L359:
	;
	F_FreeDecodedCert(m, v15+int32(16))
	mBase = m.M
	v1483 = m.ExcPending
	if v1483 != 0 {
		goto L4
	} else {
		goto L360
	}
L360:
	;
	v2634 = int32(0)
	goto L1
L361:
	;
	v1488 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v1489 = m.ExcPending
	if v1489 != 0 {
		goto L4
	} else {
		goto L362
	}
L362:
	;
	if v1488 == int32(0) {
		goto L363
	} else {
		goto L364
	}
L363:
	;
	F_wolfSSL_X509_EXTENSION_free(m, v33)
	mBase = m.M
	v1493 = m.ExcPending
	if v1493 != 0 {
		goto L4
	} else {
		goto L366
	}
L364:
	;
	goto L365
L365:
	;
	v1499, v1499__h = 0x0, 0x0
	v1500 = int32(0)
	base.Simd_p_v128_store(m, v1488, v1500, v1499, v1499__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1488)), 16, 8))) = int64(12884901888)
	v1504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
	if v1504 == v1500 {
		goto L368
	} else {
		goto L369
	}
L366:
	;
	F_FreeDecodedCert(m, v15+int32(16))
	mBase = m.M
	v1497 = m.ExcPending
	if v1497 != 0 {
		goto L4
	} else {
		goto L367
	}
L367:
	;
	v2634 = int32(0)
	goto L1
L368:
	;
	v1558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	if v1558 == int32(0) {
		goto L384
	} else {
		goto L385
	}
L369:
	;
	v1507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
	if v1507 <= int32(0) {
		goto L368
	} else {
		goto L370
	}
L370:
	;
	v1511 = F_wolfSSL_Malloc(m, int32(176))
	mBase = m.M
	v1512 = m.ExcPending
	if v1512 != 0 {
		goto L4
	} else {
		goto L371
	}
L371:
	;
	if v1511 == int32(0) {
		goto L372
	} else {
		goto L373
	}
L372:
	;
	v1515 = int32(0)
	F_wolfSSL_sk_X509_NAME_pop_free(m, v1488, v1515)
	mBase = m.M
	v1518 = m.ExcPending
	if v1518 != 0 {
		goto L4
	} else {
		goto L375
	}
L373:
	;
	goto L374
L374:
	;
	v1525 = int32(0)
	base.MemoryFill(m, v1511, v1525, int32(176))
	v1529 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1511)), 72, 1))) = uint8(v1529)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1511)), 168, 4))) = v1511 + int32(80)
	v1534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1511)), 4, 4))) = v1534
	v1536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1511)), 52, 8))) = int64(768799145991)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1511)), 60, 4))) = v1536
	v1540 = F_wolfSSL_sk_X509_NAME_push(m, v1488, v1511)
	mBase = m.M
	v1541 = m.ExcPending
	if v1541 != 0 {
		goto L4
	} else {
		goto L378
	}
L375:
	;
	F_wolfSSL_X509_EXTENSION_free(m, v33)
	mBase = m.M
	v1520 = m.ExcPending
	if v1520 != 0 {
		goto L4
	} else {
		goto L376
	}
L376:
	;
	F_FreeDecodedCert(m, v15+int32(16))
	mBase = m.M
	v1524 = m.ExcPending
	if v1524 != 0 {
		goto L4
	} else {
		goto L377
	}
L377:
	;
	v2634 = v1515
	goto L1
L378:
	;
	if int32(0) < v1540 {
		goto L368
	} else {
		goto L379
	}
L379:
	;
	F_wolfSSL_ASN1_OBJECT_free(m, v1511)
	mBase = m.M
	v1545 = m.ExcPending
	if v1545 != 0 {
		goto L4
	} else {
		goto L380
	}
L380:
	;
	F_wolfSSL_sk_X509_NAME_pop_free(m, v1488, int32(0))
	mBase = m.M
	v1548 = m.ExcPending
	if v1548 != 0 {
		goto L4
	} else {
		goto L381
	}
L381:
	;
	F_wolfSSL_X509_EXTENSION_free(m, v33)
	mBase = m.M
	v1550 = m.ExcPending
	if v1550 != 0 {
		goto L4
	} else {
		goto L382
	}
L382:
	;
	F_FreeDecodedCert(m, v15+int32(16))
	mBase = m.M
	v1554 = m.ExcPending
	if v1554 != 0 {
		goto L4
	} else {
		goto L383
	}
L383:
	;
	v2634 = v1525
	goto L1
L384:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 128, 4))) = v1488
	goto L260
L385:
	;
	v1561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4)))
	if v1561 <= int32(0) {
		goto L384
	} else {
		goto L386
	}
L386:
	;
	v1565 = F_wolfSSL_Malloc(m, int32(176))
	mBase = m.M
	v1566 = m.ExcPending
	if v1566 != 0 {
		goto L4
	} else {
		goto L387
	}
L387:
	;
	if v1565 == int32(0) {
		goto L388
	} else {
		goto L389
	}
L388:
	;
	v1569 = int32(0)
	F_wolfSSL_sk_X509_NAME_pop_free(m, v1488, v1569)
	mBase = m.M
	v1572 = m.ExcPending
	if v1572 != 0 {
		goto L4
	} else {
		goto L391
	}
L389:
	;
	goto L390
L390:
	;
	v1579 = int32(0)
	base.MemoryFill(m, v1565, v1579, int32(176))
	v1583 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1565)), 72, 1))) = uint8(v1583)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1565)), 168, 4))) = v1565 + int32(80)
	v1588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1565)), 4, 4))) = v1588
	v1590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1565)), 52, 8))) = int64(764504178695)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1565)), 60, 4))) = v1590
	v1594 = F_wolfSSL_sk_X509_NAME_push(m, v1488, v1565)
	mBase = m.M
	v1595 = m.ExcPending
	if v1595 != 0 {
		goto L4
	} else {
		goto L394
	}
L391:
	;
	F_wolfSSL_X509_EXTENSION_free(m, v33)
	mBase = m.M
	v1574 = m.ExcPending
	if v1574 != 0 {
		goto L4
	} else {
		goto L392
	}
L392:
	;
	F_FreeDecodedCert(m, v15+int32(16))
	mBase = m.M
	v1578 = m.ExcPending
	if v1578 != 0 {
		goto L4
	} else {
		goto L393
	}
L393:
	;
	v2634 = v1569
	goto L1
L394:
	;
	if int32(0) < v1594 {
		goto L384
	} else {
		goto L395
	}
L395:
	;
	F_wolfSSL_ASN1_OBJECT_free(m, v1565)
	mBase = m.M
	v1599 = m.ExcPending
	if v1599 != 0 {
		goto L4
	} else {
		goto L396
	}
L396:
	;
	F_wolfSSL_sk_X509_NAME_pop_free(m, v1488, int32(0))
	mBase = m.M
	v1602 = m.ExcPending
	if v1602 != 0 {
		goto L4
	} else {
		goto L397
	}
L397:
	;
	F_wolfSSL_X509_EXTENSION_free(m, v33)
	mBase = m.M
	v1604 = m.ExcPending
	if v1604 != 0 {
		goto L4
	} else {
		goto L398
	}
L398:
	;
	F_FreeDecodedCert(m, v15+int32(16))
	mBase = m.M
	v1608 = m.ExcPending
	if v1608 != 0 {
		goto L4
	} else {
		goto L399
	}
L399:
	;
	v2634 = v1579
	goto L1
L400:
	;
	v1617 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v1618 = m.ExcPending
	if v1618 != 0 {
		goto L4
	} else {
		goto L402
	}
L401:
	;
	if v2092 != 0 {
		goto L260
	} else {
		goto L545
	}
L402:
	;
	if v1617 == int32(0) {
		v2092 = int32(0)
		goto L401
	} else {
		goto L403
	}
L403:
	;
	v1621, v1621__h = 0x0, 0x0
	v1622 = int32(0)
	base.Simd_p_v128_store(m, v1617, v1622, v1621, v1621__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1617)), 16, 8))) = int64(4294967296)
	v1626 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 354, 1))))
	if v1626&int32(32) == v1622 {
		goto L406
	} else {
		goto L407
	}
L404:
	;
	v2092 = int32(0)
	goto L401
L405:
	;
	F_wolfSSL_GENERAL_NAME_type_free(m, v1647)
	mBase = m.M
	v2014 = m.ExcPending
	if v2014 != 0 {
		goto L4
	} else {
		goto L528
	}
L406:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 128, 4))) = v1617
	v2002 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	v2005 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4))) = int32(base.Ui32(v2002)>>(uint(int32(14))%32)) & v2005
	v2092 = v2005
	goto L401
L407:
	;
	v1631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	if v1631 == int32(0) {
		goto L406
	} else {
		goto L408
	}
L408:
	;
	v1645 = v1631
	goto L409
L409:
	;
	v1647 = F_wolfSSL_Malloc(m, int32(8))
	mBase = m.M
	v1648 = m.ExcPending
	if v1648 != 0 {
		goto L4
	} else {
		goto L412
	}
L410:
	;
	goto L406
L411:
	;
	base.MemoryFill(m, v1652, int32(0), int32(88))
	v1716 = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1647)), 0, 4))) = v1716
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1647)), 4, 4))) = v1652
	v1719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1645)), 4, 4)))
	if base.Ui32(v1716) < base.Ui32(v1719) {
		goto L405
	} else {
		goto L435
	}
L412:
	;
	if v1647 != 0 {
		goto L413
	} else {
		goto L414
	}
L413:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1647)), 0, 8))) = int64(0)
	v1652 = F_wolfSSL_Malloc(m, int32(88))
	mBase = m.M
	v1653 = m.ExcPending
	if v1653 != 0 {
		goto L4
	} else {
		goto L416
	}
L414:
	;
	goto L415
L415:
	;
	v1661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1617)), 20, 4)))
	if base.Ui32(int32(20)) < base.Ui32(v1661) {
		goto L420
	} else {
		goto L421
	}
L416:
	;
	if v1652 != 0 {
		goto L411
	} else {
		goto L417
	}
L417:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1647)), 4, 4))) = int32(0)
	F_wolfSSL_GENERAL_NAME_type_free(m, v1647)
	mBase = m.M
	v1657 = m.ExcPending
	if v1657 != 0 {
		goto L4
	} else {
		goto L418
	}
L418:
	;
	F_wolfSSL_Free(m, v1647)
	mBase = m.M
	v1659 = m.ExcPending
	if v1659 != 0 {
		goto L4
	} else {
		goto L419
	}
L419:
	;
	goto L415
L420:
	;
	v1698 = v1617
	goto L431
L421:
	;
	if int32(base.Ui32(int32(1802911))>>(uint(v1661)%32))&int32(1) == int32(0) {
		goto L420
	} else {
		goto L422
	}
L422:
	;
	v1674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1661<<(uint(int32(2))%32)+int32(18534308))), 0, 4)))
	v1676 = v1617
	goto L423
L423:
	;
	v1687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1676)), 16, 4)))
	v1688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1676)), 20, 4)))
	if v1688 != int32(5) {
		goto L425
	} else {
		goto L426
	}
L424:
	;
	v2092 = int32(0)
	goto L401
L425:
	;
	v1691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1676)), 4, 4)))
	m.T0[v1674].(func(*base.Module, int32))(m, v1691)
	mBase = m.M
	v1693 = m.ExcPending
	if v1693 != 0 {
		goto L4
	} else {
		goto L428
	}
L426:
	;
	goto L427
L427:
	;
	F_wolfSSL_Free(m, v1676)
	mBase = m.M
	v1695 = m.ExcPending
	if v1695 != 0 {
		goto L4
	} else {
		goto L429
	}
L428:
	;
	goto L427
L429:
	;
	if v1687 != 0 {
		v1676 = v1687
		goto L423
	} else {
		goto L430
	}
L430:
	;
	goto L424
L431:
	;
	v1709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1698)), 16, 4)))
	F_wolfSSL_Free(m, v1698)
	mBase = m.M
	v1711 = m.ExcPending
	if v1711 != 0 {
		goto L4
	} else {
		goto L433
	}
L432:
	;
	v2092 = int32(0)
	goto L401
L433:
	;
	if v1709 != 0 {
		v1698 = v1709
		goto L431
	} else {
		goto L434
	}
L434:
	;
	goto L432
L435:
	;
	if int32(1)<<(uint(v1719)%32)&int32(710) == int32(0) {
		goto L438
	} else {
		goto L439
	}
L436:
	;
	v1839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1617)), 0, 4)))
	if v1839 == int32(0) {
		goto L487
	} else {
		goto L488
	}
L437:
	;
	v1831 = F_wolfssl_dns_entry_othername_to_gn(m, v1645, v1647)
	mBase = m.M
	v1832 = m.ExcPending
	if v1832 != 0 {
		goto L4
	} else {
		goto L484
	}
L438:
	;
	if v1719 == int32(0) {
		goto L437
	} else {
		goto L441
	}
L439:
	;
	goto L440
L440:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1647)), 0, 4))) = v1719
	v1770 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1645)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1652)), 64, 4))) = v1770
	v1772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1645)), 12, 4)))
	v1774 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1647)), 4, 4)))
	v1775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1774)), 64, 4)))
	if v1775 != 0 {
		goto L457
	} else {
		goto L458
	}
L441:
	;
	if v1719 != int32(4) {
		goto L405
	} else {
		goto L442
	}
L442:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1647)), 0, 4))) = int32(4)
	v1734 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1652)), 64, 4)))
	if v1734 <= int32(0) {
		goto L443
	} else {
		goto L444
	}
L443:
	;
	F_wolfSSL_Free(m, v1652)
	mBase = m.M
	v1749 = m.ExcPending
	if v1749 != 0 {
		goto L4
	} else {
		goto L448
	}
L444:
	;
	v1737 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1652)), 84, 1))))
	if v1737&int32(1) == int32(0) {
		goto L443
	} else {
		goto L445
	}
L445:
	;
	v1742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1652)), 76, 4)))
	if v1742 == int32(0) {
		goto L443
	} else {
		goto L446
	}
L446:
	;
	F_wolfSSL_Free(m, v1742)
	mBase = m.M
	v1746 = m.ExcPending
	if v1746 != 0 {
		goto L4
	} else {
		goto L447
	}
L447:
	;
	goto L443
L448:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1647)), 4, 4))) = int32(0)
	v1753 = F_wolfSSL_Malloc(m, int32(1292))
	mBase = m.M
	v1754 = m.ExcPending
	if v1754 != 0 {
		goto L4
	} else {
		goto L449
	}
L449:
	;
	if v1753 != 0 {
		goto L450
	} else {
		goto L451
	}
L450:
	;
	if v1753 != 0 {
		goto L454
	} else {
		goto L455
	}
L451:
	;
	goto L452
L452:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1647)), 4, 4))) = v1753
	goto L436
L453:
	;
	goto L452
L454:
	;
	v1759 = int32(0)
	base.MemoryFill(m, v1753+int32(8), v1759, int32(1280))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1753)), 1288, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1753)), 0, 4))) = v1753 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1753)), 4, 4))) = v1759
	goto L456
L455:
	;
	goto L456
L456:
	;
	goto L453
L457:
	;
	v1776 = v1772
	goto L459
L458:
	;
	v1776 = int32(1)
	goto L459
L459:
	;
	if v1776 == int32(0) {
		goto L405
	} else {
		goto L460
	}
L460:
	;
	if v1775 < int32(0) {
		goto L461
	} else {
		goto L462
	}
L461:
	;
	v1781 = F_strlen(m, v1772)
	mBase = m.M
	if v1781 < int32(0) {
		goto L405
	} else {
		goto L464
	}
L462:
	;
	v1784 = v1775
	goto L463
L463:
	;
	v1785 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1774)), 84, 1))))
	if v1785&int32(1) != 0 {
		goto L465
	} else {
		goto L466
	}
L464:
	;
	v1784 = v1781
	goto L463
L465:
	;
	v1788 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1774)), 76, 4)))
	if v1788 != 0 {
		goto L468
	} else {
		goto L469
	}
L466:
	;
	goto L467
L467:
	;
	if base.Ui32(int32(64)) <= base.Ui32(v1784) {
		goto L473
	} else {
		goto L474
	}
L468:
	;
	F_wolfSSL_Free(m, v1788)
	mBase = m.M
	v1790 = m.ExcPending
	if v1790 != 0 {
		goto L4
	} else {
		goto L471
	}
L469:
	;
	goto L470
L470:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1774)), 76, 4))) = int32(0)
	goto L467
L471:
	;
	goto L470
L472:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1774)), 84, 1))) = uint8(v1823)
	if v1772 != 0 {
		goto L478
	} else {
		goto L479
	}
L473:
	;
	v1798 = F_wolfSSL_Malloc(m, v1784+int32(1))
	mBase = m.M
	v1799 = m.ExcPending
	if v1799 != 0 {
		goto L4
	} else {
		goto L476
	}
L474:
	;
	goto L475
L475:
	;
	v1806, v1806__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1774, int32(48), v1806, v1806__h)
	base.Simd_p_v128_store(m, v1774, int32(32), v1806, v1806__h)
	base.Simd_p_v128_store(m, v1774, int32(16), v1806, v1806__h)
	base.Simd_p_v128_store(m, v1774, int32(0), v1806, v1806__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1774)), 76, 4))) = v1774
	v1819 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1774)), 84, 1))))
	v1822 = v1774
	v1823 = v1819 & int32(-2)
	goto L472
L476:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1774)), 76, 4))) = v1798
	if v1798 == int32(0) {
		goto L405
	} else {
		goto L477
	}
L477:
	;
	v1803 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1774)), 84, 1))))
	v1822 = v1798
	v1823 = v1803 | int32(1)
	goto L472
L478:
	;
	if v1784 != 0 {
		goto L481
	} else {
		goto L482
	}
L479:
	;
	goto L480
L480:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1774)), 64, 4))) = v1784
	goto L436
L481:
	;
	base.MemoryCopy(m, v1822, v1772, v1784)
	goto L483
L482:
	;
	goto L483
L483:
	;
	v1826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1774)), 76, 4)))
	v1828 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1826+v1784)), 0, 1))) = uint8(v1828)
	goto L480
L484:
	;
	if v1831 == int32(0) {
		goto L405
	} else {
		goto L485
	}
L485:
	;
	goto L436
L486:
	;
	v1988 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1645)), 0, 4)))
	if v1988 != 0 {
		v1645 = v1988
		goto L409
	} else {
		goto L527
	}
L487:
	;
	v1842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1617)), 20, 4)))
	if v1842 == int32(5) {
		goto L491
	} else {
		goto L492
	}
L488:
	;
	goto L489
L489:
	;
	v1850 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1617)), 12, 4)))
	v1852 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v1853 = m.ExcPending
	if v1853 != 0 {
		goto L4
	} else {
		goto L494
	}
L490:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1617)), 0, 4))) = int32(1)
	goto L486
L491:
	;
	v1845 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1647)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1617)), 4, 8))) = v1845
	goto L490
L492:
	;
	goto L493
L493:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1617)), 4, 4))) = v1647
	goto L490
L494:
	;
	if v1852 != 0 {
		goto L495
	} else {
		goto L496
	}
L495:
	;
	v1854, v1854__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1852, int32(0), v1854, v1854__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 12, 4))) = v1850
	v1860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1617)), 0, 4)))
	v1861 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1617)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 20, 4))) = v1861
	if v1861 == int32(5) {
		goto L499
	} else {
		goto L500
	}
L496:
	;
	goto L497
L497:
	;
	F_wolfSSL_GENERAL_NAME_type_free(m, v1647)
	mBase = m.M
	v1923 = m.ExcPending
	if v1923 != 0 {
		goto L4
	} else {
		goto L510
	}
L498:
	;
	v1868 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1617)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1617)), 0, 4))) = v1868 + int32(1)
	v1872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1617)), 16, 4)))
	if v1872 == int32(0) {
		goto L503
	} else {
		goto L504
	}
L499:
	;
	v1865 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1647)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 4, 8))) = v1865
	goto L498
L500:
	;
	goto L501
L501:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 4, 4))) = v1647
	goto L498
L502:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 0, 4))) = v1894
	v1904 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1893)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 16, 4))) = v1904
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1893)), 16, 4))) = v1852
	v1907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1617)), 0, 4)))
	if int32(0) < v1907 {
		goto L486
	} else {
		goto L509
	}
L503:
	;
	v1893 = v1617
	v1894 = v1860
	goto L502
L504:
	;
	goto L505
L505:
	;
	v1878 = v1860
	v1885 = v1872
	goto L506
L506:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1885)), 0, 4))) = v1878
	v1889 = v1878 - int32(1)
	v1890 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1885)), 16, 4)))
	if v1890 != 0 {
		v1878 = v1889
		v1885 = v1890
		goto L506
	} else {
		goto L508
	}
L507:
	;
	v1893 = v1885
	v1894 = v1889
	goto L502
L508:
	;
	goto L507
L509:
	;
	goto L497
L510:
	;
	F_wolfSSL_Free(m, v1647)
	mBase = m.M
	v1925 = m.ExcPending
	if v1925 != 0 {
		goto L4
	} else {
		goto L511
	}
L511:
	;
	v1926 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1617)), 20, 4)))
	if base.Ui32(int32(20)) < base.Ui32(v1926) {
		goto L512
	} else {
		goto L513
	}
L512:
	;
	v1962 = v1617
	goto L523
L513:
	;
	if int32(base.Ui32(int32(1802911))>>(uint(v1926)%32))&int32(1) == int32(0) {
		goto L512
	} else {
		goto L514
	}
L514:
	;
	v1939 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1926<<(uint(int32(2))%32)+int32(18534308))), 0, 4)))
	v1941 = v1617
	goto L515
L515:
	;
	v1952 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1941)), 16, 4)))
	v1953 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1941)), 20, 4)))
	if v1953 != int32(5) {
		goto L517
	} else {
		goto L518
	}
L516:
	;
	goto L404
L517:
	;
	v1956 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1941)), 4, 4)))
	m.T0[v1939].(func(*base.Module, int32))(m, v1956)
	mBase = m.M
	v1958 = m.ExcPending
	if v1958 != 0 {
		goto L4
	} else {
		goto L520
	}
L518:
	;
	goto L519
L519:
	;
	F_wolfSSL_Free(m, v1941)
	mBase = m.M
	v1960 = m.ExcPending
	if v1960 != 0 {
		goto L4
	} else {
		goto L521
	}
L520:
	;
	goto L519
L521:
	;
	if v1952 != 0 {
		v1941 = v1952
		goto L515
	} else {
		goto L522
	}
L522:
	;
	goto L516
L523:
	;
	v1973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1962)), 16, 4)))
	F_wolfSSL_Free(m, v1962)
	mBase = m.M
	v1975 = m.ExcPending
	if v1975 != 0 {
		goto L4
	} else {
		goto L525
	}
L524:
	;
	goto L404
L525:
	;
	if v1973 != 0 {
		v1962 = v1973
		goto L523
	} else {
		goto L526
	}
L526:
	;
	goto L524
L527:
	;
	goto L410
L528:
	;
	F_wolfSSL_Free(m, v1647)
	mBase = m.M
	v2016 = m.ExcPending
	if v2016 != 0 {
		goto L4
	} else {
		goto L529
	}
L529:
	;
	v2017 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1617)), 20, 4)))
	if base.Ui32(int32(20)) < base.Ui32(v2017) {
		goto L530
	} else {
		goto L531
	}
L530:
	;
	v2053 = v1617
	goto L541
L531:
	;
	if int32(base.Ui32(int32(1802911))>>(uint(v2017)%32))&int32(1) == int32(0) {
		goto L530
	} else {
		goto L532
	}
L532:
	;
	v2030 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2017<<(uint(int32(2))%32)+int32(18534308))), 0, 4)))
	v2032 = v1617
	goto L533
L533:
	;
	v2043 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2032)), 16, 4)))
	v2044 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2032)), 20, 4)))
	if v2044 != int32(5) {
		goto L535
	} else {
		goto L536
	}
L534:
	;
	goto L404
L535:
	;
	v2047 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2032)), 4, 4)))
	m.T0[v2030].(func(*base.Module, int32))(m, v2047)
	mBase = m.M
	v2049 = m.ExcPending
	if v2049 != 0 {
		goto L4
	} else {
		goto L538
	}
L536:
	;
	goto L537
L537:
	;
	F_wolfSSL_Free(m, v2032)
	mBase = m.M
	v2051 = m.ExcPending
	if v2051 != 0 {
		goto L4
	} else {
		goto L539
	}
L538:
	;
	goto L537
L539:
	;
	if v2043 != 0 {
		v2032 = v2043
		goto L533
	} else {
		goto L540
	}
L540:
	;
	goto L534
L541:
	;
	v2064 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2053)), 16, 4)))
	F_wolfSSL_Free(m, v2053)
	mBase = m.M
	v2066 = m.ExcPending
	if v2066 != 0 {
		goto L4
	} else {
		goto L543
	}
L542:
	;
	goto L404
L543:
	;
	if v2064 != 0 {
		v2053 = v2064
		goto L541
	} else {
		goto L544
	}
L544:
	;
	goto L542
L545:
	;
	F_wolfSSL_X509_EXTENSION_free(m, v33)
	mBase = m.M
	v2094 = m.ExcPending
	if v2094 != 0 {
		goto L4
	} else {
		goto L546
	}
L546:
	;
	F_FreeDecodedCert(m, v15+int32(16))
	mBase = m.M
	v2098 = m.ExcPending
	if v2098 != 0 {
		goto L4
	} else {
		goto L547
	}
L547:
	;
	v2634 = int32(0)
	goto L1
L548:
	;
	if v2126&(v2126>>(uint(int32(31))%32)) != 0 {
		goto L549
	} else {
		goto L550
	}
L549:
	;
	F_wolfSSL_X509_EXTENSION_free(m, v33)
	mBase = m.M
	v2131 = m.ExcPending
	if v2131 != 0 {
		goto L4
	} else {
		goto L552
	}
L550:
	;
	goto L551
L551:
	;
	v2137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1452, 4)))
	v2140 = F_wolfSSL_Malloc(m, v2137+int32(6))
	mBase = m.M
	v2141 = m.ExcPending
	if v2141 != 0 {
		goto L4
	} else {
		goto L554
	}
L552:
	;
	F_FreeDecodedCert(m, v15+int32(16))
	mBase = m.M
	v2135 = m.ExcPending
	if v2135 != 0 {
		goto L4
	} else {
		goto L553
	}
L553:
	;
	v2634 = int32(0)
	goto L1
L554:
	;
	if v2140 == int32(0) {
		goto L555
	} else {
		goto L556
	}
L555:
	;
	F_wolfSSL_X509_EXTENSION_free(m, v33)
	mBase = m.M
	v2145 = m.ExcPending
	if v2145 != 0 {
		goto L4
	} else {
		goto L558
	}
L556:
	;
	goto L557
L557:
	;
	v2151 = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2140)), 0, 1))) = uint8(v2151)
	v2153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1452, 4)))
	v2155 = v2140 + int32(1)
	if base.Ui32(v2153) <= base.Ui32(int32(127)) {
		goto L563
	} else {
		goto L564
	}
L558:
	;
	F_FreeDecodedCert(m, v15+int32(16))
	mBase = m.M
	v2149 = m.ExcPending
	if v2149 != 0 {
		goto L4
	} else {
		goto L559
	}
L559:
	;
	v2634 = int32(0)
	goto L1
L560:
	;
	v2213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1452, 4)))
	v2214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	if v2214 == int32(0) {
		goto L577
	} else {
		goto L578
	}
L561:
	;
	v2212 = v2176 + int32(1)
	goto L560
L562:
	;
	v2212 = v2204
	goto L560
L563:
	;
	if v2155 == int32(0) {
		v2204 = int32(1)
		goto L562
	} else {
		goto L566
	}
L564:
	;
	goto L565
L565:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v2153) {
		v2176 = int32(4)
		goto L567
	} else {
		goto L568
	}
L566:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2155)), 0, 1))) = uint8(v2153)
	v2212 = int32(1)
	goto L560
L567:
	;
	if v2155 == int32(0) {
		goto L561
	} else {
		goto L573
	}
L568:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v2153) {
		v2176 = int32(3)
		goto L567
	} else {
		goto L569
	}
L569:
	;
	if base.Ui32(v2153) < base.Ui32(int32(256)) {
		goto L570
	} else {
		goto L571
	}
L570:
	;
	v2175 = int32(1)
	goto L572
L571:
	;
	v2175 = int32(2)
	goto L572
L572:
	;
	v2176 = v2175
	goto L567
L573:
	;
	v2180 = v2176 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2155)), 0, 1))) = uint8(v2180)
	v2185 = int32(1)
	v2186 = v2176
	goto L574
L574:
	;
	v2188 = int32(255)
	v2194 = int32(base.Ui32(v2153) >> (uint(v2186&v2188<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2155+v2185)), 0, 1))) = uint8(v2194)
	v2196 = int32(1)
	v2197 = v2185 + v2196
	v2199 = v2186 - v2196
	if v2199&v2188 != 0 {
		v2185 = v2197
		v2186 = v2199
		goto L574
	} else {
		goto L576
	}
L575:
	;
	v2204 = v2197
	goto L562
L576:
	;
	goto L575
L577:
	;
	v2218 = F_wolfSSL_Malloc(m, int32(176))
	mBase = m.M
	v2219 = m.ExcPending
	if v2219 != 0 {
		goto L4
	} else {
		goto L580
	}
L578:
	;
	v2231 = v2214
	goto L579
L579:
	;
	v2234 = v2212 + v2213 + int32(1)
	v2235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2231)), 4, 4)))
	v2236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2231)), 72, 1))))
	if v2236&int32(2) != 0 {
		goto L583
	} else {
		goto L584
	}
L580:
	;
	if v2218 == int32(0) {
		goto L79
	} else {
		goto L581
	}
L581:
	;
	base.MemoryFill(m, v2218, int32(0), int32(176))
	v2225 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2218)), 72, 1))) = uint8(v2225)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2218)), 168, 4))) = v2218 + int32(80)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v2218
	v2231 = v2218
	goto L579
L582:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2271)), 60, 4))) = v2234
	v2275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1452, 4)))
	if v2275 != 0 {
		goto L598
	} else {
		goto L599
	}
L583:
	;
	v2240 = v2235
	goto L585
L584:
	;
	if v2235 != 0 {
		v2271 = v2231
		goto L582
	} else {
		goto L586
	}
L585:
	;
	v2241 = F_wolfSSL_Realloc(m, v2240, v2234)
	mBase = m.M
	v2242 = m.ExcPending
	if v2242 != 0 {
		goto L4
	} else {
		goto L587
	}
L586:
	;
	v2240 = int32(0)
	goto L585
L587:
	;
	v2243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	if v2241 != 0 {
		v2250 = v2243
		goto L588
	} else {
		goto L589
	}
L588:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2250)), 4, 4))) = v2241
	v2253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v2254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2253)), 4, 4)))
	if v2254 == int32(0) {
		goto L592
	} else {
		goto L593
	}
L589:
	;
	v2244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2243)), 4, 4)))
	if v2244 == int32(0) {
		v2250 = v2243
		goto L588
	} else {
		goto L590
	}
L590:
	;
	F_wolfSSL_Free(m, v2244)
	mBase = m.M
	v2248 = m.ExcPending
	if v2248 != 0 {
		goto L4
	} else {
		goto L591
	}
L591:
	;
	v2249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v2250 = v2249
	goto L588
L592:
	;
	F_wolfSSL_X509_EXTENSION_free(m, v33)
	mBase = m.M
	v2258 = m.ExcPending
	if v2258 != 0 {
		goto L4
	} else {
		goto L595
	}
L593:
	;
	goto L594
L594:
	;
	v2266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2253)), 72, 1))))
	v2268 = v2266 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2253)), 72, 1))) = uint8(v2268)
	v2270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v2271 = v2270
	goto L582
L595:
	;
	F_FreeDecodedCert(m, v15+int32(16))
	mBase = m.M
	v2262 = m.ExcPending
	if v2262 != 0 {
		goto L4
	} else {
		goto L596
	}
L596:
	;
	F_wolfSSL_Free(m, v2140)
	mBase = m.M
	v2264 = m.ExcPending
	if v2264 != 0 {
		goto L4
	} else {
		goto L597
	}
L597:
	;
	v2634 = int32(0)
	goto L1
L598:
	;
	v2278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1444, 4)))
	base.MemoryCopy(m, v2140+int32(2), v99+v2278, v2275)
	goto L600
L599:
	;
	goto L600
L600:
	;
	v2281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v2282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2281)), 60, 4)))
	if v2282 != 0 {
		goto L601
	} else {
		goto L602
	}
L601:
	;
	v2283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2281)), 4, 4)))
	base.MemoryCopy(m, v2283, v2140, v2282)
	goto L603
L602:
	;
	goto L603
L603:
	;
	F_wolfSSL_Free(m, v2140)
	mBase = m.M
	v2286 = m.ExcPending
	if v2286 != 0 {
		goto L4
	} else {
		goto L604
	}
L604:
	;
	v2287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2287)), 52, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4))) = int32(0)
	v2292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1452, 4)))
	v2293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1444, 4)))
	v2294 = v2292 + v2293
	if base.Ui32(v100) <= base.Ui32(v2294) {
		v2325 = v2294
		goto L605
	} else {
		goto L606
	}
L605:
	;
	if base.Ui32(v2325) < base.Ui32(v100) {
		goto L617
	} else {
		goto L618
	}
L606:
	;
	v2296 = v2294 + v99
	v2297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2296)), 0, 1))))
	if v2297 != int32(1) {
		v2325 = v2294
		goto L605
	} else {
		goto L607
	}
L607:
	;
	v2301 = v2294 + int32(2)
	if base.Ui32(v100) <= base.Ui32(v2301) {
		goto L609
	} else {
		goto L610
	}
L608:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4))) = int32(1)
	v2325 = v2294 + int32(3)
	goto L605
L609:
	;
	v2310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	F_wolfSSL_ASN1_OBJECT_free(m, v2310)
	mBase = m.M
	v2312 = m.ExcPending
	if v2312 != 0 {
		goto L4
	} else {
		goto L613
	}
L610:
	;
	v2303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2296)), 1, 1))))
	if v2303 != int32(1) {
		goto L609
	} else {
		goto L611
	}
L611:
	;
	v2307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2301+v99)), 0, 1))))
	if v2307 == int32(255) {
		goto L608
	} else {
		goto L612
	}
L612:
	;
	goto L609
L613:
	;
	F_wolfSSL_X509_EXTENSION_free(m, v33)
	mBase = m.M
	v2314 = m.ExcPending
	if v2314 != 0 {
		goto L4
	} else {
		goto L614
	}
L614:
	;
	F_FreeDecodedCert(m, v15+int32(16))
	mBase = m.M
	v2318 = m.ExcPending
	if v2318 != 0 {
		goto L4
	} else {
		goto L615
	}
L615:
	;
	v2634 = int32(0)
	goto L1
L616:
	;
	v2342 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1440, 4))) = v2325 + v2342
	v2345 = int32(0)
	v2347 = v15 + int32(1440)
	v2349 = v15 + int32(1452)
	v2358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2347)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2349)), 0, 4))) = v2345
	v2361 = int32(-132)
	v2363 = v2358 + v2342
	if base.Ui32(v100) < base.Ui32(v2363) {
		v2524 = v2361
		goto L625
	} else {
		goto L626
	}
L617:
	;
	v2329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2325+v99)), 0, 1))))
	if v2329 == int32(4) {
		goto L616
	} else {
		goto L620
	}
L618:
	;
	goto L619
L619:
	;
	v2332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	F_wolfSSL_ASN1_OBJECT_free(m, v2332)
	mBase = m.M
	v2334 = m.ExcPending
	if v2334 != 0 {
		goto L4
	} else {
		goto L621
	}
L620:
	;
	goto L619
L621:
	;
	F_wolfSSL_X509_EXTENSION_free(m, v33)
	mBase = m.M
	v2336 = m.ExcPending
	if v2336 != 0 {
		goto L4
	} else {
		goto L622
	}
L622:
	;
	F_FreeDecodedCert(m, v15+int32(16))
	mBase = m.M
	v2340 = m.ExcPending
	if v2340 != 0 {
		goto L4
	} else {
		goto L623
	}
L623:
	;
	v2634 = int32(0)
	goto L1
L624:
	;
	if v2542 <= int32(0) {
		goto L661
	} else {
		goto L662
	}
L625:
	;
	v2542 = v2524
	goto L624
L626:
	;
	v2366 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v2358)), 0, 1))))
	v2367 = base.I32_extend8_s(v2366)
	if int32(0) <= v2367 {
		goto L628
	} else {
		goto L629
	}
L627:
	;
	if base.Ui32(v100) < base.Ui32(v2502+v2505) {
		v2524 = int32(-132)
		goto L625
	} else {
		goto L657
	}
L628:
	;
	v2502 = v2366
	v2505 = v2363
	goto L627
L629:
	;
	goto L630
L630:
	;
	v2371 = v2366 & int32(127)
	if v2367 != int32(-128) {
		goto L634
	} else {
		goto L635
	}
L631:
	;
	v2494 = int32(-140)
	if v2486 < int32(0) {
		v2524 = v2494
		goto L625
	} else {
		goto L655
	}
L632:
	;
	v2395 = int32(3)
	v2396 = v2366 & v2395
	if base.Ui32(v2395) <= base.Ui32(v2371-int32(1)) {
		goto L645
	} else {
		goto L646
	}
L633:
	;
	v2391 = v2358 + int32(2)
	if base.Ui32(v100) < base.Ui32(v2391) {
		v2524 = v2361
		goto L625
	} else {
		goto L643
	}
L634:
	;
	if v2371 == int32(1) {
		goto L633
	} else {
		goto L637
	}
L635:
	;
	v2385 = v2345
	goto L636
L636:
	;
	v2386 = v2363 + v2371
	if base.Ui32(v100) < base.Ui32(v2386) {
		v2524 = v2361
		goto L625
	} else {
		goto L641
	}
L637:
	;
	if base.Ui32(int32(4)) < base.Ui32(v2371) {
		goto L638
	} else {
		goto L639
	}
L638:
	;
	v2542 = int32(-140)
	goto L624
L639:
	;
	goto L640
L640:
	;
	v2385 = int32(1) << (uint(v2371<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L636
L641:
	;
	if v2371 != 0 {
		v2393 = v2385
		v2394 = v2386
		goto L632
	} else {
		goto L642
	}
L642:
	;
	v2486 = int32(0)
	v2489 = v2363
	v2492 = v2385
	goto L631
L643:
	;
	v2393 = int32(128)
	v2394 = v2391
	goto L632
L644:
	;
	v2486 = v2474
	v2489 = v2394
	v2492 = v2393
	goto L631
L645:
	;
	v2403 = v2366 & int32(124)
	v2406 = v2358 + v2403 + int32(1)
	v2411 = v2403
	goto L648
L646:
	;
	v2441 = int32(0)
	v2444 = v2363
	goto L647
L647:
	;
	v2454 = v2441
	v2455 = v99 + v2444
	v2456 = v2396
	goto L652
L648:
	;
	v2420 = v2411 - int32(4)
	if v2420 != 0 {
		v2411 = v2420
		goto L648
	} else {
		goto L650
	}
L649:
	;
	v2424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v2406-int32(4))), 0, 4)))
	v2430 = int32(8)
	v2434 = int32(base.Ui32((v2424^base.I32_rotr(v2424, int32(16)))&int32(-16711936))>>(uint(v2430)%32)) ^ base.I32_rotr(v2424, v2430)
	if v2396 == int32(0) {
		v2474 = v2434
		goto L644
	} else {
		goto L651
	}
L650:
	;
	goto L649
L651:
	;
	v2441 = v2434
	v2444 = v2406
	goto L647
L652:
	;
	v2462 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2455)), 0, 1))))
	v2465 = v2462 | v2454<<(uint(int32(8))%32)
	v2466 = int32(1)
	v2469 = v2456 - v2466
	if v2469 != 0 {
		v2454 = v2465
		v2455 = v2455 + v2466
		v2456 = v2469
		goto L652
	} else {
		goto L654
	}
L653:
	;
	v2474 = v2465
	goto L644
L654:
	;
	goto L653
L655:
	;
	if base.Ui32(v2486) < base.Ui32(v2492) {
		v2524 = v2494
		goto L625
	} else {
		goto L656
	}
L656:
	;
	v2502 = v2486
	v2505 = v2489
	goto L627
L657:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2347)), 0, 4))) = v2505
	if v2502 == int32(0) {
		goto L658
	} else {
		goto L659
	}
L658:
	;
	v2542 = int32(0)
	goto L624
L659:
	;
	goto L660
L660:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2349)), 0, 4))) = v2502
	v2524 = v2502
	goto L625
L661:
	;
	v2545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	F_wolfSSL_ASN1_OBJECT_free(m, v2545)
	mBase = m.M
	v2547 = m.ExcPending
	if v2547 != 0 {
		goto L4
	} else {
		goto L664
	}
L662:
	;
	goto L663
L663:
	;
	v2554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1452, 4)))
	v2555 = F_wolfSSL_Malloc(m, v2554)
	mBase = m.M
	v2556 = m.ExcPending
	if v2556 != 0 {
		goto L4
	} else {
		goto L667
	}
L664:
	;
	F_wolfSSL_X509_EXTENSION_free(m, v33)
	mBase = m.M
	v2549 = m.ExcPending
	if v2549 != 0 {
		goto L4
	} else {
		goto L665
	}
L665:
	;
	F_FreeDecodedCert(m, v15+int32(16))
	mBase = m.M
	v2553 = m.ExcPending
	if v2553 != 0 {
		goto L4
	} else {
		goto L666
	}
L666:
	;
	v2634 = v2345
	goto L1
L667:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 84, 4))) = v2555
	v2558 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 92, 1))))
	v2560 = v2558 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 92, 1))) = uint8(v2560)
	if v2555 == int32(0) {
		goto L668
	} else {
		goto L669
	}
L668:
	;
	F_wolfSSL_X509_EXTENSION_free(m, v33)
	mBase = m.M
	v2565 = m.ExcPending
	if v2565 != 0 {
		goto L4
	} else {
		goto L671
	}
L669:
	;
	goto L670
L670:
	;
	v2571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1452, 4)))
	if v2571 != 0 {
		goto L673
	} else {
		goto L674
	}
L671:
	;
	F_FreeDecodedCert(m, v15+int32(16))
	mBase = m.M
	v2569 = m.ExcPending
	if v2569 != 0 {
		goto L4
	} else {
		goto L672
	}
L672:
	;
	v2634 = int32(0)
	goto L1
L673:
	;
	v2572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1440, 4)))
	base.MemoryCopy(m, v2555, v99+v2572, v2571)
	goto L675
L674:
	;
	goto L675
L675:
	;
	v2575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1452, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 72, 4))) = v2575
	goto L118
L676:
	;
	v2593 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v2594 = m.ExcPending
	if v2594 != 0 {
		goto L4
	} else {
		goto L679
	}
L677:
	;
	v2601 = v2589
	goto L678
L678:
	;
	v2604 = F_wolfSSL_sk_insert(m, v2601, v33, int32(-1))
	mBase = m.M
	v2605 = m.ExcPending
	if v2605 != 0 {
		goto L4
	} else {
		goto L684
	}
L679:
	;
	if v2593 != 0 {
		goto L680
	} else {
		goto L681
	}
L680:
	;
	v2595, v2595__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v2593, int32(0), v2595, v2595__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2593)), 16, 8))) = int64(30064771072)
	goto L682
L681:
	;
	goto L682
L682:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v2593
	v2601 = v2593
	goto L678
L683:
	;
	F_FreeDecodedCert(m, v15+int32(16))
	mBase = m.M
	v2614 = m.ExcPending
	if v2614 != 0 {
		goto L4
	} else {
		goto L689
	}
L684:
	;
	if int32(0) < v2604 {
		goto L685
	} else {
		goto L686
	}
L685:
	;
	v2610 = v33
	goto L683
L686:
	;
	goto L687
L687:
	;
	F_wolfSSL_X509_EXTENSION_free(m, v33)
	mBase = m.M
	v2609 = m.ExcPending
	if v2609 != 0 {
		goto L4
	} else {
		goto L688
	}
L688:
	;
	v2610 = int32(0)
	goto L683
L689:
	;
	v2634 = v2610
	goto L1
L690:
	;
	F_FreeDecodedCert(m, v15+int32(16))
	mBase = m.M
	v2620 = m.ExcPending
	if v2620 != 0 {
		goto L4
	} else {
		goto L691
	}
L691:
	;
	v2634 = v329
	goto L1
L692:
	;
	F_wolfSSL_X509_EXTENSION_free(m, v33)
	mBase = m.M
	v2627 = m.ExcPending
	if v2627 != 0 {
		goto L4
	} else {
		goto L693
	}
L693:
	;
	F_FreeDecodedCert(m, v15+int32(16))
	mBase = m.M
	v2631 = m.ExcPending
	if v2631 != 0 {
		goto L4
	} else {
		goto L694
	}
L694:
	;
	v2634 = v2621
	goto L1
}
func F_wolfSSL_X509_verify_cert(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66, v66__h uint64
	_, _ = v66, v66__h
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121, v121__h uint64
	_, _ = v121, v121__h
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v134, v134__h uint64
	_, _ = v134, v134__h
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v180 int32
	_ = v180
	var v188 int32
	_ = v188
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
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
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v268 int32
	_ = v268
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v288 int32
	_ = v288
	var v294 int32
	_ = v294
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v367 int32
	_ = v367
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v383 int64
	_ = v383
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v406 int64
	_ = v406
	var v409 int32
	_ = v409
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v430 int32
	_ = v430
	var v435 int32
	_ = v435
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v478 int32
	_ = v478
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v487 int32
	_ = v487
	var v490 int64
	_ = v490
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v513 int64
	_ = v513
	var v516 int32
	_ = v516
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v537 int32
	_ = v537
	var v542 int32
	_ = v542
	var v562 int32
	_ = v562
	var v565 int32
	_ = v565
	var v568 int32
	_ = v568
	var v571 int32
	_ = v571
	var v574 int64
	_ = v574
	var v581 int32
	_ = v581
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v597 int64
	_ = v597
	var v600 int32
	_ = v600
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v621 int32
	_ = v621
	var v626 int32
	_ = v626
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v664 int32
	_ = v664
	var v672 int32
	_ = v672
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v708 int32
	_ = v708
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v720 int32
	_ = v720
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v726 int32
	_ = v726
	var v729 int32
	_ = v729
	var v731 int32
	_ = v731
	var v735 int32
	_ = v735
	var v740 int32
	_ = v740
	var v741 int32
	_ = v741
	var v752 int32
	_ = v752
	var v760 int32
	_ = v760
	var v763 int32
	_ = v763
	var v764 int32
	_ = v764
	var v772 int32
	_ = v772
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v798 int32
	_ = v798
	var v801 int32
	_ = v801
	var v804 int32
	_ = v804
	var v807 int64
	_ = v807
	var v814 int32
	_ = v814
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v825 int32
	_ = v825
	var v826 int32
	_ = v826
	var v830 int64
	_ = v830
	var v833 int32
	_ = v833
	var v838 int32
	_ = v838
	var v839 int32
	_ = v839
	var v854 int32
	_ = v854
	var v859 int32
	_ = v859
	var v866 int32
	_ = v866
	var v875 int32
	_ = v875
	var v879 int32
	_ = v879
	var v880 int32
	_ = v880
	var v888 int32
	_ = v888
	var v889 int32
	_ = v889
	var v896 int32
	_ = v896
	var v898 int32
	_ = v898
	var v908 int32
	_ = v908
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v921 int32
	_ = v921
	var v931 int32
	_ = v931
	var v935 int32
	_ = v935
	var v938 int32
	_ = v938
	var v943 int32
	_ = v943
	var v953 int32
	_ = v953
	var v964 int32
	_ = v964
	var v965 int32
	_ = v965
	var v967 int32
	_ = v967
	var __phi967 int32
	_ = __phi967
	var v972 int32
	_ = v972
	var __phi972 int32
	_ = __phi972
	var v983 int32
	_ = v983
	var v987 int32
	_ = v987
	var v989 int32
	_ = v989
	var v990 int32
	_ = v990
	var v1005 int32
	_ = v1005
	var v1008 int32
	_ = v1008
	var v1011 int32
	_ = v1011
	var v1012 int32
	_ = v1012
	var v1014 int32
	_ = v1014
	var v1015 int32
	_ = v1015
	var v1018 int32
	_ = v1018
	var v1029 int32
	_ = v1029
	var v1044 int32
	_ = v1044
	var v1047 int32
	_ = v1047
	var v1050 int64
	_ = v1050
	var v1057 int32
	_ = v1057
	var v1059 int32
	_ = v1059
	var v1060 int32
	_ = v1060
	var v1068 int32
	_ = v1068
	var v1069 int32
	_ = v1069
	var v1073 int64
	_ = v1073
	var v1076 int32
	_ = v1076
	var v1080 int32
	_ = v1080
	var v1084 int32
	_ = v1084
	var v1089 int32
	_ = v1089
	var v1102 int32
	_ = v1102
	var v1103 int32
	_ = v1103
	var v1105 int32
	_ = v1105
	var v1106 int32
	_ = v1106
	var v1122 int32
	_ = v1122
	var v1143 int32
	_ = v1143
	var v1145 int32
	_ = v1145
	var v1164 int32
	_ = v1164
	var v1165 int32
	_ = v1165
	var v1178 int32
	_ = v1178
	var v1186 int32
	_ = v1186
	var v1196 int32
	_ = v1196
	var v1197 int32
	_ = v1197
	var v1200 int32
	_ = v1200
	var v1202 int32
	_ = v1202
	var v1204 int32
	_ = v1204
	var v1212 int32
	_ = v1212
	var v1222 int32
	_ = v1222
	var v1224 int32
	_ = v1224
	var v1228 int32
	_ = v1228
	var v1234 int32
	_ = v1234
	var v1237 int32
	_ = v1237
	var v1242 int32
	_ = v1242
	var v1243 int32
	_ = v1243
	var v1246 int32
	_ = v1246
	var v1256 int32
	_ = v1256
	var v1257 int32
	_ = v1257
	var v1267 int32
	_ = v1267
	var v1268 int32
	_ = v1268
	var v1271 int32
	_ = v1271
	var v1277 int32
	_ = v1277
	var v1280 int32
	_ = v1280
	var v1283 int32
	_ = v1283
	var v1289 int32
	_ = v1289
	var __phi1289 int32
	_ = __phi1289
	var v1290 int32
	_ = v1290
	var __phi1290 int32
	_ = __phi1290
	var v1305 int32
	_ = v1305
	var v1306 int32
	_ = v1306
	var v1313 int32
	_ = v1313
	var v1314 int32
	_ = v1314
	var v1321 int32
	_ = v1321
	var v1333 int32
	_ = v1333
	var v1335 int32
	_ = v1335
	var v1337 int32
	_ = v1337
	var v1353 int32
	_ = v1353
	var v1358 int32
	_ = v1358
	var v1362 int32
	_ = v1362
	var v1365 int32
	_ = v1365
	var v1369 int32
	_ = v1369
	var v1371 int32
	_ = v1371
	var v1374 int32
	_ = v1374
	var v1389 int32
	_ = v1389
	var v1396 int32
	_ = v1396
	var v1398 int32
	_ = v1398
	var v1418 int32
	_ = v1418
	var v1421 int32
	_ = v1421
	var v1424 int32
	_ = v1424
	var v1425 int32
	_ = v1425
	var v1426 int32
	_ = v1426
	var v1427 int32
	_ = v1427
	var v1428 int32
	_ = v1428
	var v1431 int32
	_ = v1431
	var v1432 int32
	_ = v1432
	var v1434 int32
	_ = v1434
	var v1435 int32
	_ = v1435
	var v1440 int32
	_ = v1440
	var v1441 int32
	_ = v1441
	var v1446 int32
	_ = v1446
	var v1447 int32
	_ = v1447
	var v1454 int32
	_ = v1454
	var v1458 int32
	_ = v1458
	v2 = int32(0)
	v15, v15__h = 0x0, 0x0
	v18 = m.G0
	v20 = v18 - int32(16)
	m.G0 = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = v2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v2
	v28 = int32(-1)
	if l0 == v2 {
		v1458 = v28
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v20 + int32(16)
	return v1458
L2:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v31 == int32(0) {
		v1458 = v28
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	if v34 == int32(0) {
		v1458 = v28
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v37 == int32(0) {
		v1458 = v28
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 152, 4)))
	if v40 == int32(0) {
		v1458 = v28
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 36, 4)))
	if v44 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v1242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	if v1243 <= int32(0) {
		v1337 = v1242
		goto L320
	} else {
		goto L321
	}
L8:
	;
	if v74 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L9:
	;
	v46 = v44
	goto L11
L10:
	;
	v46 = v45
	goto L11
L11:
	;
	if v46 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v49 = F_addAllButSelfSigned(m, v46, v43, v20+int32(8))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	if v43 != 0 {
		goto L18
	} else {
		goto L19
	}
L15:
	;
	return int32(0)
L16:
	;
	v73 = v2
	v74 = v49
	goto L8
L17:
	;
	v62 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L15
	} else {
		goto L23
	}
L18:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	if int32(0) < v53 {
		goto L17
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v59 = F_addAllButSelfSigned(m, int32(0), v43, v20+int32(8))
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L15
	} else {
		goto L22
	}
L21:
	;
	goto L20
L22:
	;
	v73 = v2
	v74 = v59
	goto L8
L23:
	;
	if v62 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 16, 8))) = int64(0)
	v66, v66__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v62, int32(0), v66, v66__h)
	goto L26
L25:
	;
	goto L26
L26:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v71 = F_addAllButSelfSigned(m, v62, v69, int32(0))
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L15
	} else {
		goto L27
	}
L27:
	;
	v73 = v62
	v74 = v71
	goto L8
L28:
	;
	v1228 = v2
	v1234 = int32(0)
	v1237 = v2
	goto L7
L29:
	;
	goto L30
L30:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v78 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v80 = v78
	goto L34
L32:
	;
	goto L33
L33:
	;
	v117 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L15
	} else {
		goto L38
	}
L34:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 16, 4)))
	F_wolfSSL_Free(m, v80)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L15
	} else {
		goto L36
	}
L35:
	;
	goto L33
L36:
	;
	if v96 != 0 {
		v80 = v96
		goto L34
	} else {
		goto L37
	}
L37:
	;
	goto L35
L38:
	;
	if v117 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 16, 8))) = int64(0)
	v121, v121__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v117, int32(0), v121, v121__h)
	goto L41
L40:
	;
	goto L41
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v117
	v126 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L15
	} else {
		goto L42
	}
L42:
	;
	if v126 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v1228 = int32(1)
	v1234 = int32(0)
	v1237 = v2
	goto L7
L44:
	;
	goto L45
L45:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 16, 8))) = int64(0)
	v134, v134__h = 0x0, 0x0
	v135 = int32(0)
	base.Simd_p_v128_store(m, v126, v135, v134, v134__h)
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v138 <= v135 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v143 = int32(101)
	goto L48
L47:
	;
	v143 = v138 + int32(1)
	goto L48
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = v143
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v159 = v143
	v161 = v2
	goto L49
L49:
	;
	v165 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v165
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v168 == v165 {
		goto L59
	} else {
		goto L60
	}
L50:
	;
	v935 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
	if v935 <= int32(0) {
		goto L260
	} else {
		goto L261
	}
L51:
	;
	goto L50
L52:
	;
	F_X509VerifyCertSetupRetry(m, l0, v46, v126, v20+int32(4), v143)
	mBase = m.M
	v914 = m.ExcPending
	if v914 != 0 {
		goto L15
	} else {
		goto L258
	}
L53:
	;
	if v889 == int32(0) {
		v921 = v888
		v931 = v898
		goto L51
	} else {
		goto L256
	}
L54:
	;
	v908 = int32(-1)
	goto L52
L55:
	;
	v879 = int32(1)
	v880 = v159 - v879
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = v880
	v888 = v879
	v889 = v866
	v896 = v880
	v898 = v875
	goto L53
L56:
	;
	v458 = F_X509StoreVerifyCert(m, l0)
	mBase = m.M
	v459 = m.ExcPending
	if v459 != 0 {
		goto L15
	} else {
		goto L146
	}
L57:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	if v310 == v168 {
		goto L98
	} else {
		goto L99
	}
L58:
	;
	switch v309 {
	case 0:
		goto L56
	case 1:
		goto L57
	default:
		v921 = int32(-1)
		v931 = v161
		goto L51
	}
L59:
	;
	v309 = int32(-1)
	goto L58
L60:
	;
	goto L61
L61:
	;
	if v46 == int32(0) {
		v294 = v165
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v309 = v294
	goto L58
L63:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	if v180 <= int32(0) {
		v294 = v165
		goto L62
	} else {
		goto L64
	}
L64:
	;
	v188 = v165
	goto L65
L65:
	;
	if v188 != 0 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	v294 = int32(0)
	goto L62
L67:
	;
	v196 = v188
	v197 = v46
	goto L70
L68:
	;
	v216 = int32(0)
	v217 = v46
	goto L69
L69:
	;
	if v217 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L70:
	;
	v203 = v196 - int32(1)
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 16, 4)))
	if v204 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	v216 = base.B2i32(v203 != int32(0))
	v217 = v204
	goto L69
L72:
	;
	goto L71
L73:
	;
	if base.Ui32(int32(1)) < base.Ui32(v196) {
		v196 = v203
		v197 = v204
		goto L70
	} else {
		goto L74
	}
L74:
	;
	goto L72
L75:
	;
	v288 = v188 + int32(1)
	if v288 != v180 {
		v188 = v288
		goto L65
	} else {
		goto L97
	}
L76:
	;
	if v216 != 0 {
		goto L75
	} else {
		goto L77
	}
L77:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 4, 4)))
	if v224 == int32(0) {
		goto L75
	} else {
		goto L78
	}
L78:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 760, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 2052, 4)))
	if v227 != v228 {
		goto L75
	} else {
		goto L79
	}
L79:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 752, 4)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 2044, 4)))
	v232 = F_memcmp(m, v230, v231, v227)
	mBase = m.M
	if v232 != 0 {
		goto L75
	} else {
		goto L80
	}
L80:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 168, 4)))
	if v233 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v245 = int32(0)
	if v188 != 0 {
		goto L86
	} else {
		goto L87
	}
L82:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 176, 4)))
	if v236 == int32(0) {
		goto L81
	} else {
		goto L83
	}
L83:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 328, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 336, 4)))
	if v239 != v240 {
		goto L75
	} else {
		goto L84
	}
L84:
	;
	v242 = F_memcmp(m, v233, v236, v239)
	mBase = m.M
	if v242 != 0 {
		goto L75
	} else {
		goto L85
	}
L85:
	;
	goto L81
L86:
	;
	v247 = v46
	v251 = v188
	goto L89
L87:
	;
	v268 = v46
	v276 = int32(0)
	goto L88
L88:
	;
	if v268 == int32(0) {
		v280 = v245
		goto L94
	} else {
		goto L95
	}
L89:
	;
	v256 = v251 - int32(1)
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 16, 4)))
	if v257 == int32(0) {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	v268 = v257
	v276 = base.B2i32(v256 != int32(0))
	goto L88
L91:
	;
	goto L90
L92:
	;
	if base.Ui32(int32(1)) < base.Ui32(v251) {
		v247 = v257
		v251 = v256
		goto L89
	} else {
		goto L93
	}
L93:
	;
	goto L91
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v280
	v309 = int32(1)
	goto L58
L95:
	;
	if v276 != 0 {
		v280 = v245
		goto L94
	} else {
		goto L96
	}
L96:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 4, 4)))
	v280 = v279
	goto L94
L97:
	;
	goto L66
L98:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v313 = F_wolfSSL_sk_X509_push(m, v312, v168)
	mBase = m.M
	v314 = m.ExcPending
	if v314 != 0 {
		goto L15
	} else {
		goto L101
	}
L99:
	;
	goto L100
L100:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v317 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v317
	if v310 == v317 {
		goto L54
	} else {
		goto L102
	}
L101:
	;
	v921 = int32(1)
	v931 = v161
	goto L51
L102:
	;
	if v316 == int32(0) {
		goto L54
	} else {
		goto L103
	}
L103:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 152, 4)))
	if v323 == int32(0) {
		goto L54
	} else {
		goto L104
	}
L104:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 24, 4)))
	if v326 != 0 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 22, 1))))
	if v329&int32(32) != 0 {
		goto L108
	} else {
		goto L109
	}
L106:
	;
	v334 = int32(1)
	goto L107
L107:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 8, 4)))
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 12, 4)))
	v340 = F_AllocDer(m, v20+int32(12), v337, v338, int32(0))
	mBase = m.M
	v341 = m.ExcPending
	if v341 != 0 {
		goto L15
	} else {
		goto L111
	}
L108:
	;
	v332 = int32(5)
	goto L110
L109:
	;
	v332 = int32(1)
	goto L110
L110:
	;
	v334 = v332
	goto L107
L111:
	;
	if v340 == int32(0) {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 152, 4)))
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 8, 4)))
	if v345 != 0 {
		goto L115
	} else {
		goto L116
	}
L113:
	;
	v356 = v340
	goto L114
L114:
	;
	if v356 != int32(1) {
		v908 = v356
		goto L52
	} else {
		goto L119
	}
L115:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4)))
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 4)))
	base.MemoryCopy(m, v347, v348, v345)
	goto L117
L116:
	;
	goto L117
L117:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 4, 4)))
	v354 = F_AddCA(m, v350, v20+int32(12), int32(3), v334)
	mBase = m.M
	v355 = m.ExcPending
	if v355 != 0 {
		goto L15
	} else {
		goto L118
	}
L118:
	;
	v356 = v354
	goto L114
L119:
	;
	v360 = F_X509StoreVerifyCert(m, l0)
	mBase = m.M
	v361 = m.ExcPending
	if v361 != 0 {
		goto L15
	} else {
		goto L120
	}
L120:
	;
	if v360 != int32(1) {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	F_X509VerifyCertSetupRetry(m, l0, v46, v126, v20+int32(4), v143)
	mBase = m.M
	v367 = m.ExcPending
	if v367 != 0 {
		goto L15
	} else {
		goto L124
	}
L122:
	;
	goto L123
L123:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v371 == int32(0) {
		goto L125
	} else {
		goto L126
	}
L124:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	v888 = v360
	v889 = int32(1)
	v896 = v370
	v898 = base.B2i32(v159 < v143-int32(1))
	goto L53
L125:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v310
	v456 = int32(1)
	v866 = v456
	v875 = v456
	goto L55
L126:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v374 == int32(0) {
		goto L125
	} else {
		goto L127
	}
L127:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 4)))
	if v377 == int32(0) {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 20, 4)))
	if v380 == int32(5) {
		goto L131
	} else {
		goto L132
	}
L129:
	;
	goto L130
L130:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 12, 4)))
	v392 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v393 = m.ExcPending
	if v393 != 0 {
		goto L15
	} else {
		goto L134
	}
L131:
	;
	v383 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 4, 8))) = v383
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 4))) = int32(1)
	goto L125
L132:
	;
	goto L133
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 4, 4))) = v374
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 4))) = int32(1)
	goto L125
L134:
	;
	if v392 == int32(0) {
		goto L125
	} else {
		goto L135
	}
L135:
	;
	base.Simd_p_v128_store(m, v392, int32(0), v15, v15__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 12, 4))) = v390
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 4)))
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 20, 4))) = v402
	if v402 == int32(5) {
		goto L137
	} else {
		goto L138
	}
L136:
	;
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 4))) = v409 + int32(1)
	v414 = v401
	v416 = v371
	goto L140
L137:
	;
	v406 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 4, 8))) = v406
	goto L136
L138:
	;
	goto L139
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 4, 4))) = v374
	goto L136
L140:
	;
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 16, 4)))
	if v430 != 0 {
		goto L142
	} else {
		goto L143
	}
L141:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 0, 4))) = v414
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 16, 4))) = v435
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 16, 4))) = v392
	goto L125
L142:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 0, 4))) = v414
	v414 = v414 - int32(1)
	v416 = v430
	goto L140
L143:
	;
	goto L144
L144:
	;
	goto L141
L145:
	;
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v562 == int32(0) {
		goto L174
	} else {
		goto L175
	}
L146:
	;
	if v458 == int32(1) {
		goto L145
	} else {
		goto L147
	}
L147:
	;
	v462 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 66, 1))))
	if v462&int32(8) == int32(0) {
		goto L149
	} else {
		goto L150
	}
L148:
	;
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v478 == int32(0) {
		goto L145
	} else {
		goto L155
	}
L149:
	;
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 24, 4)))
	v469 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 22, 1))))
	if v469&int32(8) == int32(0) {
		v908 = v458
		goto L52
	} else {
		goto L152
	}
L150:
	;
	goto L151
L151:
	;
	if v161 != int32(1) {
		v908 = v458
		goto L52
	} else {
		goto L154
	}
L152:
	;
	if v161 != int32(1) {
		v908 = v458
		goto L52
	} else {
		goto L153
	}
L153:
	;
	goto L148
L154:
	;
	goto L148
L155:
	;
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v481 == int32(0) {
		goto L145
	} else {
		goto L156
	}
L156:
	;
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 0, 4)))
	if v484 == int32(0) {
		goto L157
	} else {
		goto L158
	}
L157:
	;
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 20, 4)))
	if v487 == int32(5) {
		goto L160
	} else {
		goto L161
	}
L158:
	;
	goto L159
L159:
	;
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 12, 4)))
	v499 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v500 = m.ExcPending
	if v500 != 0 {
		goto L15
	} else {
		goto L163
	}
L160:
	;
	v490 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 4, 8))) = v490
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 0, 4))) = int32(1)
	goto L145
L161:
	;
	goto L162
L162:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 4, 4))) = v481
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 0, 4))) = int32(1)
	goto L145
L163:
	;
	if v499 == int32(0) {
		goto L145
	} else {
		goto L164
	}
L164:
	;
	base.Simd_p_v128_store(m, v499, int32(0), v15, v15__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 12, 4))) = v497
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 0, 4)))
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 20, 4))) = v509
	if v509 == int32(5) {
		goto L166
	} else {
		goto L167
	}
L165:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 0, 4))) = v516 + int32(1)
	v521 = v508
	v522 = v478
	goto L169
L166:
	;
	v513 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 4, 8))) = v513
	goto L165
L167:
	;
	goto L168
L168:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 4, 4))) = v481
	goto L165
L169:
	;
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 16, 4)))
	if v537 != 0 {
		goto L171
	} else {
		goto L172
	}
L170:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 0, 4))) = v521
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 16, 4))) = v542
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 16, 4))) = v499
	goto L145
L171:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 0, 4))) = v521
	v521 = v521 - int32(1)
	v522 = v537
	goto L169
L172:
	;
	goto L173
L173:
	;
	goto L170
L174:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = int32(0)
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	if v648 != 0 {
		goto L194
	} else {
		goto L195
	}
L175:
	;
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v565 == int32(0) {
		goto L174
	} else {
		goto L176
	}
L176:
	;
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 0, 4)))
	if v568 == int32(0) {
		goto L177
	} else {
		goto L178
	}
L177:
	;
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 20, 4)))
	if v571 == int32(5) {
		goto L180
	} else {
		goto L181
	}
L178:
	;
	goto L179
L179:
	;
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 12, 4)))
	v583 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v584 = m.ExcPending
	if v584 != 0 {
		goto L15
	} else {
		goto L183
	}
L180:
	;
	v574 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 4, 8))) = v574
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 0, 4))) = int32(1)
	goto L174
L181:
	;
	goto L182
L182:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 4, 4))) = v565
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 0, 4))) = int32(1)
	goto L174
L183:
	;
	if v583 == int32(0) {
		goto L174
	} else {
		goto L184
	}
L184:
	;
	base.Simd_p_v128_store(m, v583, int32(0), v15, v15__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 12, 4))) = v581
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 0, 4)))
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 20, 4))) = v593
	if v593 == int32(5) {
		goto L186
	} else {
		goto L187
	}
L185:
	;
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 0, 4))) = v600 + int32(1)
	v605 = v592
	v606 = v562
	goto L189
L186:
	;
	v597 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 4, 8))) = v597
	goto L185
L187:
	;
	goto L188
L188:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 4, 4))) = v565
	goto L185
L189:
	;
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 16, 4)))
	if v621 != 0 {
		goto L191
	} else {
		goto L192
	}
L190:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 0, 4))) = v605
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 16, 4))) = v626
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 16, 4))) = v583
	goto L174
L191:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 0, 4))) = v605
	v605 = v605 - int32(1)
	v606 = v621
	goto L189
L192:
	;
	goto L193
L193:
	;
	goto L190
L194:
	;
	v651 = v648
	goto L196
L195:
	;
	v649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 40, 4)))
	v651 = v650
	goto L196
L196:
	;
	v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v653 = int32(0)
	if v652 == v653 {
		goto L198
	} else {
		goto L199
	}
L197:
	;
	v794 = int32(0)
	v795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	if v795 == v794 {
		v866 = v794
		v875 = v161
		goto L55
	} else {
		goto L237
	}
L198:
	;
	goto L197
L199:
	;
	goto L200
L200:
	;
	if v651 == int32(0) {
		goto L201
	} else {
		goto L202
	}
L201:
	;
	goto L197
L202:
	;
	v664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 0, 4)))
	if v664 <= int32(0) {
		goto L201
	} else {
		goto L203
	}
L203:
	;
	v672 = v653
	goto L204
L204:
	;
	if v672 != 0 {
		goto L206
	} else {
		goto L207
	}
L205:
	;
	goto L201
L206:
	;
	v680 = v672
	v681 = v651
	goto L209
L207:
	;
	v700 = int32(0)
	v701 = v651
	goto L208
L208:
	;
	if v701 == int32(0) {
		goto L214
	} else {
		goto L215
	}
L209:
	;
	v687 = v680 - int32(1)
	v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 16, 4)))
	if v688 == int32(0) {
		goto L211
	} else {
		goto L212
	}
L210:
	;
	v700 = base.B2i32(v687 != int32(0))
	v701 = v688
	goto L208
L211:
	;
	goto L210
L212:
	;
	if base.Ui32(int32(1)) < base.Ui32(v680) {
		v680 = v687
		v681 = v688
		goto L209
	} else {
		goto L213
	}
L213:
	;
	goto L211
L214:
	;
	v772 = v672 + int32(1)
	if v772 != v664 {
		v672 = v772
		goto L204
	} else {
		goto L236
	}
L215:
	;
	if v700 != 0 {
		goto L214
	} else {
		goto L216
	}
L216:
	;
	v708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v701)), 4, 4)))
	if v708 == int32(0) {
		goto L214
	} else {
		goto L217
	}
L217:
	;
	v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 760, 4)))
	v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 2052, 4)))
	if v711 != v712 {
		goto L214
	} else {
		goto L218
	}
L218:
	;
	v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 752, 4)))
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 2044, 4)))
	v716 = F_memcmp(m, v714, v715, v711)
	mBase = m.M
	if v716 != 0 {
		goto L214
	} else {
		goto L219
	}
L219:
	;
	v717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 168, 4)))
	if v717 == int32(0) {
		goto L220
	} else {
		goto L221
	}
L220:
	;
	v729 = int32(0)
	if v672 != 0 {
		goto L225
	} else {
		goto L226
	}
L221:
	;
	v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 176, 4)))
	if v720 == int32(0) {
		goto L220
	} else {
		goto L222
	}
L222:
	;
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 328, 4)))
	v724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 336, 4)))
	if v723 != v724 {
		goto L214
	} else {
		goto L223
	}
L223:
	;
	v726 = F_memcmp(m, v717, v720, v723)
	mBase = m.M
	if v726 != 0 {
		goto L214
	} else {
		goto L224
	}
L224:
	;
	goto L220
L225:
	;
	v731 = v651
	v735 = v672
	goto L228
L226:
	;
	v752 = v651
	v760 = int32(0)
	goto L227
L227:
	;
	if v752 == int32(0) {
		v764 = v729
		goto L233
	} else {
		goto L234
	}
L228:
	;
	v740 = v735 - int32(1)
	v741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 16, 4)))
	if v741 == int32(0) {
		goto L230
	} else {
		goto L231
	}
L229:
	;
	v752 = v741
	v760 = base.B2i32(v740 != int32(0))
	goto L227
L230:
	;
	goto L229
L231:
	;
	if base.Ui32(int32(1)) < base.Ui32(v735) {
		v731 = v741
		v735 = v740
		goto L228
	} else {
		goto L232
	}
L232:
	;
	goto L230
L233:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v764
	goto L197
L234:
	;
	if v760 != 0 {
		v764 = v729
		goto L233
	} else {
		goto L235
	}
L235:
	;
	v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 4, 4)))
	v764 = v763
	goto L233
L236:
	;
	goto L205
L237:
	;
	v798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v798 == int32(0) {
		v866 = v794
		v875 = v161
		goto L55
	} else {
		goto L238
	}
L238:
	;
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 0, 4)))
	if v801 == int32(0) {
		goto L239
	} else {
		goto L240
	}
L239:
	;
	v804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 20, 4)))
	if v804 == int32(5) {
		goto L242
	} else {
		goto L243
	}
L240:
	;
	goto L241
L241:
	;
	v814 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 12, 4)))
	v816 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v817 = m.ExcPending
	if v817 != 0 {
		goto L15
	} else {
		goto L245
	}
L242:
	;
	v807 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 4, 8))) = v807
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 0, 4))) = int32(1)
	v866 = v794
	v875 = v161
	goto L55
L243:
	;
	goto L244
L244:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 4, 4))) = v795
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 0, 4))) = int32(1)
	v866 = v794
	v875 = v161
	goto L55
L245:
	;
	if v816 == int32(0) {
		v866 = v794
		v875 = v161
		goto L55
	} else {
		goto L246
	}
L246:
	;
	base.Simd_p_v128_store(m, v816, int32(0), v15, v15__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 12, 4))) = v814
	v825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 0, 4)))
	v826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 20, 4))) = v826
	if v826 == int32(5) {
		goto L248
	} else {
		goto L249
	}
L247:
	;
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 0, 4))) = v833 + int32(1)
	v838 = v825
	v839 = v798
	goto L251
L248:
	;
	v830 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 4, 8))) = v830
	goto L247
L249:
	;
	goto L250
L250:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 4, 4))) = v795
	goto L247
L251:
	;
	v854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839)), 16, 4)))
	if v854 != 0 {
		goto L253
	} else {
		goto L254
	}
L252:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 0, 4))) = v838
	v859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 16, 4))) = v859
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839)), 16, 4))) = v816
	v866 = v794
	v875 = v161
	goto L55
L253:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 0, 4))) = v838
	v838 = v838 - int32(1)
	v839 = v854
	goto L251
L254:
	;
	goto L255
L255:
	;
	goto L252
L256:
	;
	if int32(0) < v896 {
		v159 = v896
		v161 = v898
		goto L49
	} else {
		goto L257
	}
L257:
	;
	v921 = v888
	v931 = v898
	goto L51
L258:
	;
	v915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	if int32(0) < v915 {
		v159 = v915
		goto L49
	} else {
		goto L259
	}
L259:
	;
	v921 = v908
	v931 = v161
	goto L51
L260:
	;
	v1164 = base.B2i32(v931 == int32(1))
	v1165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 20, 4)))
	if base.Ui32(int32(20)) < base.Ui32(v1165) {
		goto L305
	} else {
		goto L306
	}
L261:
	;
	v938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
	if v938 == int32(0) {
		goto L260
	} else {
		goto L262
	}
L262:
	;
	v943 = v938
	v953 = int32(0)
	goto L263
L263:
	;
	if v943 == int32(0) {
		goto L265
	} else {
		goto L266
	}
L265:
	;
	v1143 = v953 + int32(1)
	if v1143 == v935 {
		goto L260
	} else {
		goto L304
	}
L266:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4))) = v943 - int32(1)
	v964 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 16, 4)))
	if v964 != 0 {
		goto L268
	} else {
		goto L269
	}
L267:
	;
	if v46 == int32(0) {
		goto L265
	} else {
		goto L283
	}
L268:
	;
	v965 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v964)), 16, 4)))
	if v965 != 0 {
		goto L271
	} else {
		goto L272
	}
L269:
	;
	goto L270
L270:
	;
	v1015 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 20, 4)))
	if v1015 == int32(5) {
		goto L265
	} else {
		goto L281
	}
L271:
	;
	__phi967 = v964
	__phi972 = v965
	v967 = __phi967
	v972 = __phi972
	goto L274
L272:
	;
	v989 = v964
	v990 = v126
	goto L273
L273:
	;
	v1005 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v990)), 16, 4))) = v1005
	v1008 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v989)), 20, 4)))
	if v1008 != int32(5) {
		goto L277
	} else {
		goto L278
	}
L274:
	;
	v983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 0, 4))) = v983 - int32(1)
	v987 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v972)), 16, 4)))
	if v987 != 0 {
		__phi967 = v972
		__phi972 = v987
		v967 = __phi967
		v972 = __phi972
		goto L274
	} else {
		goto L276
	}
L275:
	;
	v989 = v972
	v990 = v967
	goto L273
L276:
	;
	goto L275
L277:
	;
	v1011 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v989)), 4, 4)))
	v1012 = v1011
	goto L279
L278:
	;
	v1012 = v1005
	goto L279
L279:
	;
	F_wolfSSL_Free(m, v989)
	mBase = m.M
	v1014 = m.ExcPending
	if v1014 != 0 {
		goto L15
	} else {
		goto L280
	}
L280:
	;
	v1029 = v1012
	goto L267
L281:
	;
	v1018 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 4, 4)))
	if v1018 == int32(0) {
		goto L265
	} else {
		goto L282
	}
L282:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 4, 4))) = int32(0)
	v1029 = v1018
	goto L267
L283:
	;
	if v1029 == int32(0) {
		goto L265
	} else {
		goto L284
	}
L284:
	;
	v1044 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	if v1044 == int32(0) {
		goto L285
	} else {
		goto L286
	}
L285:
	;
	v1047 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 20, 4)))
	if v1047 == int32(5) {
		goto L288
	} else {
		goto L289
	}
L286:
	;
	goto L287
L287:
	;
	v1057 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 4)))
	v1059 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v1060 = m.ExcPending
	if v1060 != 0 {
		goto L15
	} else {
		goto L291
	}
L288:
	;
	v1050 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 8))) = v1050
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = int32(1)
	goto L265
L289:
	;
	goto L290
L290:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4))) = v1029
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = int32(1)
	goto L265
L291:
	;
	if v1059 == int32(0) {
		goto L265
	} else {
		goto L292
	}
L292:
	;
	base.Simd_p_v128_store(m, v1059, int32(0), v15, v15__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1059)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1059)), 12, 4))) = v1057
	v1068 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	v1069 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1059)), 20, 4))) = v1069
	if v1069 == int32(5) {
		goto L294
	} else {
		goto L295
	}
L293:
	;
	v1076 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v1076 + int32(1)
	v1080 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 4)))
	if v1080 == int32(0) {
		goto L298
	} else {
		goto L299
	}
L294:
	;
	v1073 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1059)), 4, 8))) = v1073
	goto L293
L295:
	;
	goto L296
L296:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1059)), 4, 4))) = v1029
	goto L293
L297:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1059)), 0, 4))) = v1105
	v1122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1106)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1059)), 16, 4))) = v1122
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1106)), 16, 4))) = v1059
	goto L265
L298:
	;
	v1105 = v1068
	v1106 = v46
	goto L297
L299:
	;
	goto L300
L300:
	;
	v1084 = v1068
	v1089 = v1080
	goto L301
L301:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1089)), 0, 4))) = v1084
	v1102 = v1084 - int32(1)
	v1103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1089)), 16, 4)))
	if v1103 != 0 {
		v1084 = v1102
		v1089 = v1103
		goto L301
	} else {
		goto L303
	}
L302:
	;
	v1105 = v1102
	v1106 = v1089
	goto L297
L303:
	;
	goto L302
L304:
	;
	v1145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
	v943 = v1145
	v953 = v1143
	goto L263
L305:
	;
	v1212 = v126
	goto L316
L306:
	;
	if int32(base.Ui32(int32(1802911))>>(uint(v1165)%32))&int32(1) == int32(0) {
		goto L305
	} else {
		goto L307
	}
L307:
	;
	v1178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1165<<(uint(int32(2))%32)+int32(18534308))), 0, 4)))
	v1186 = v126
	goto L308
L308:
	;
	v1196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1186)), 16, 4)))
	v1197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1186)), 20, 4)))
	if v1197 != int32(5) {
		goto L310
	} else {
		goto L311
	}
L309:
	;
	v1228 = v921
	v1234 = v1164
	v1237 = v147
	goto L7
L310:
	;
	v1200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1186)), 4, 4)))
	m.T0[v1178].(func(*base.Module, int32))(m, v1200)
	mBase = m.M
	v1202 = m.ExcPending
	if v1202 != 0 {
		goto L15
	} else {
		goto L313
	}
L311:
	;
	goto L312
L312:
	;
	F_wolfSSL_Free(m, v1186)
	mBase = m.M
	v1204 = m.ExcPending
	if v1204 != 0 {
		goto L15
	} else {
		goto L314
	}
L313:
	;
	goto L312
L314:
	;
	if v1196 != 0 {
		v1186 = v1196
		goto L308
	} else {
		goto L315
	}
L315:
	;
	goto L309
L316:
	;
	v1222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 16, 4)))
	F_wolfSSL_Free(m, v1212)
	mBase = m.M
	v1224 = m.ExcPending
	if v1224 != 0 {
		goto L15
	} else {
		goto L318
	}
L317:
	;
	v1228 = v921
	v1234 = v1164
	v1237 = v147
	goto L7
L318:
	;
	if v1222 != 0 {
		v1212 = v1222
		goto L316
	} else {
		goto L319
	}
L319:
	;
	goto L317
L320:
	;
	v1353 = int32(0)
	if base.B2i32(v1337 != v1353)&v1234 == v1353 {
		goto L340
	} else {
		goto L341
	}
L321:
	;
	v1246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1242)), 36, 4)))
	if v1246 == int32(0) {
		v1337 = v1242
		goto L320
	} else {
		goto L322
	}
L322:
	;
	v1256 = v1243
	v1257 = int32(0)
	goto L323
L323:
	;
	v1267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1267)), 36, 4)))
	if v1268 == int32(0) {
		v1321 = v1256
		goto L325
	} else {
		goto L326
	}
L324:
	;
	v1335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1337 = v1335
	goto L320
L325:
	;
	v1333 = v1257 + int32(1)
	if v1333 < v1321 {
		v1256 = v1321
		v1257 = v1333
		goto L323
	} else {
		goto L339
	}
L326:
	;
	v1271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1268)), 0, 4)))
	if v1271 == int32(0) {
		v1321 = v1256
		goto L325
	} else {
		goto L327
	}
L327:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1268)), 0, 4))) = v1271 - int32(1)
	v1277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1268)), 16, 4)))
	if v1277 == int32(0) {
		goto L328
	} else {
		goto L329
	}
L328:
	;
	v1280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1268)), 20, 4)))
	if v1280 == int32(5) {
		v1321 = v1256
		goto L325
	} else {
		goto L331
	}
L329:
	;
	goto L330
L330:
	;
	__phi1289 = v1268
	__phi1290 = v1277
	v1289 = __phi1289
	v1290 = __phi1290
	goto L333
L331:
	;
	v1283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1268)), 4, 4)))
	if v1283 == int32(0) {
		v1321 = v1256
		goto L325
	} else {
		goto L332
	}
L332:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1268)), 4, 4))) = int32(0)
	v1321 = v1256
	goto L325
L333:
	;
	v1305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1290)), 16, 4)))
	if v1305 != 0 {
		goto L335
	} else {
		goto L336
	}
L334:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289)), 16, 4))) = int32(0)
	F_wolfSSL_Free(m, v1290)
	mBase = m.M
	v1313 = m.ExcPending
	if v1313 != 0 {
		goto L15
	} else {
		goto L338
	}
L335:
	;
	v1306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1290)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1290)), 0, 4))) = v1306 - int32(1)
	__phi1289 = v1290
	__phi1290 = v1305
	v1289 = __phi1289
	v1290 = __phi1290
	goto L333
L336:
	;
	goto L337
L337:
	;
	goto L334
L338:
	;
	v1314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	v1321 = v1314
	goto L325
L339:
	;
	goto L324
L340:
	;
	if v1237 != 0 {
		goto L353
	} else {
		goto L354
	}
L341:
	;
	v1358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1337)), 4, 4)))
	if v1358 == int32(0) {
		goto L340
	} else {
		goto L342
	}
L342:
	;
	v1362 = v1358 + int32(92)
	v1365 = F___pthread_mutex_lock(m, v1362)
	mBase = m.M
	goto L344
L343:
	;
	if v1365 != 0 {
		goto L340
	} else {
		goto L347
	}
L344:
	;
	goto L346
L346:
	;
	goto L343
L347:
	;
	v1369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1358)), 44, 4)))
	F_FreeSignerTableType(m, v1358, int32(11), int32(3), v1369)
	mBase = m.M
	v1371 = m.ExcPending
	if v1371 != 0 {
		goto L15
	} else {
		goto L348
	}
L348:
	;
	v1374 = F___pthread_mutex_unlock(m, v1362)
	mBase = m.M
	goto L350
L349:
	;
	goto L340
L350:
	;
	goto L352
L352:
	;
	goto L349
L353:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v1237
	goto L355
L354:
	;
	goto L355
L355:
	;
	if v73 != 0 {
		goto L356
	} else {
		goto L357
	}
L356:
	;
	v1389 = v73
	goto L359
L357:
	;
	goto L358
L358:
	;
	if v1228 != int32(1) {
		v1454 = v1228
		goto L363
	} else {
		goto L364
	}
L359:
	;
	v1396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1389)), 16, 4)))
	F_wolfSSL_Free(m, v1389)
	mBase = m.M
	v1398 = m.ExcPending
	if v1398 != 0 {
		goto L15
	} else {
		goto L361
	}
L360:
	;
	goto L358
L361:
	;
	if v1396 != 0 {
		v1389 = v1396
		goto L359
	} else {
		goto L362
	}
L362:
	;
	goto L360
L363:
	;
	v1458 = base.B2i32(v1454 == int32(1))
	goto L1
L364:
	;
	v1418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v1418 == int32(0) {
		v1454 = v1228
		goto L363
	} else {
		goto L365
	}
L365:
	;
	v1421 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1418)), 24, 1))))
	if v1421 != 0 {
		goto L367
	} else {
		goto L368
	}
L366:
	;
	v1447 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v1447
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v1446
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v1237
	v1454 = v1447
	goto L363
L367:
	;
	v1424 = v1418 + int32(24)
	v1425 = F_strlen(m, v1424)
	mBase = m.M
	v1426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1418)), 280, 4)))
	v1427 = F_wolfSSL_X509_check_host(m, v1237, v1424, v1425, v1426, v1418)
	mBase = m.M
	v1428 = m.ExcPending
	if v1428 != 0 {
		goto L15
	} else {
		goto L370
	}
L368:
	;
	v1432 = v1418
	goto L369
L369:
	;
	v1434 = int32(1)
	v1435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1432)), 284, 1))))
	if v1435 == int32(0) {
		v1454 = v1434
		goto L363
	} else {
		goto L372
	}
L370:
	;
	if v1427 == int32(0) {
		v1446 = int32(62)
		goto L366
	} else {
		goto L371
	}
L371:
	;
	v1431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v1432 = v1431
	goto L369
L372:
	;
	v1440 = F_wolfSSL_X509_check_ip_asc(m, v1237, v1432+int32(284), v1432)
	mBase = m.M
	v1441 = m.ExcPending
	if v1441 != 0 {
		goto L15
	} else {
		goto L373
	}
L373:
	;
	if v1440 != 0 {
		v1454 = v1434
		goto L363
	} else {
		goto L374
	}
L374:
	;
	v1446 = int32(64)
	goto L366
}
func F_wolfssl_x509_make_der(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v199 int32
	_ = v199
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v222 int32
	_ = v222
	var v229 int32
	_ = v229
	var v249 int32
	_ = v249
	var v268 int32
	_ = v268
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v302 int32
	_ = v302
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v326 int32
	_ = v326
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v350 int32
	_ = v350
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v373 int32
	_ = v373
	var v380 int32
	_ = v380
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v429 int32
	_ = v429
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v486 int32
	_ = v486
	var v491 int32
	_ = v491
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v509 int32
	_ = v509
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v525 int32
	_ = v525
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v533 int32
	_ = v533
	var v537 int32
	_ = v537
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v545 int32
	_ = v545
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v576 int32
	_ = v576
	var v579 int32
	_ = v579
	var v584 int32
	_ = v584
	var v594 int32
	_ = v594
	var v598 int32
	_ = v598
	var v604 int32
	_ = v604
	var v608 int32
	_ = v608
	var v615 int32
	_ = v615
	var v617 int32
	_ = v617
	var v625 int32
	_ = v625
	var v629 int32
	_ = v629
	var v635 int32
	_ = v635
	var v638 int32
	_ = v638
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v645 int32
	_ = v645
	var v650 int32
	_ = v650
	var v663 int32
	_ = v663
	var v665 int32
	_ = v665
	var v668 int32
	_ = v668
	var v679 int32
	_ = v679
	var v681 int32
	_ = v681
	var v703 int32
	_ = v703
	var v707 int32
	_ = v707
	var v710 int32
	_ = v710
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v720 int32
	_ = v720
	var v725 int32
	_ = v725
	var v735 int32
	_ = v735
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v741 int32
	_ = v741
	var v745 int32
	_ = v745
	var v748 int32
	_ = v748
	var v757 int32
	_ = v757
	var v760 int32
	_ = v760
	var v762 int32
	_ = v762
	var v765 int32
	_ = v765
	var v769 int32
	_ = v769
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
	var v777 int32
	_ = v777
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v796 int32
	_ = v796
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v801 int32
	_ = v801
	var v808 int32
	_ = v808
	var v811 int32
	_ = v811
	var v816 int32
	_ = v816
	var v826 int32
	_ = v826
	var v830 int32
	_ = v830
	var v836 int32
	_ = v836
	var v840 int32
	_ = v840
	var v847 int32
	_ = v847
	var v849 int32
	_ = v849
	var v857 int32
	_ = v857
	var v861 int32
	_ = v861
	var v867 int32
	_ = v867
	var v870 int32
	_ = v870
	var v873 int32
	_ = v873
	var v874 int32
	_ = v874
	var v877 int32
	_ = v877
	var v882 int32
	_ = v882
	var v895 int32
	_ = v895
	var v897 int32
	_ = v897
	var v900 int32
	_ = v900
	var v911 int32
	_ = v911
	var v913 int32
	_ = v913
	var v935 int32
	_ = v935
	var v939 int32
	_ = v939
	var v944 int32
	_ = v944
	var v949 int32
	_ = v949
	var v950 int32
	_ = v950
	var v951 int32
	_ = v951
	var v954 int32
	_ = v954
	var v956 int32
	_ = v956
	var v959 int32
	_ = v959
	var v965 int32
	_ = v965
	var v966 int32
	_ = v966
	var v969 int32
	_ = v969
	var v975 int32
	_ = v975
	var v982 int32
	_ = v982
	var v987 int32
	_ = v987
	var v988 int32
	_ = v988
	var v1001 int32
	_ = v1001
	var v1006 int32
	_ = v1006
	var v1011 int32
	_ = v1011
	var v1013 int32
	_ = v1013
	var v1014 int32
	_ = v1014
	var v1017 int32
	_ = v1017
	var v1018 int32
	_ = v1018
	var v1021 int32
	_ = v1021
	var v1023 int32
	_ = v1023
	var v1042 int32
	_ = v1042
	var v1043 int32
	_ = v1043
	var v1048 int32
	_ = v1048
	var v1051 int32
	_ = v1051
	var v1052 int32
	_ = v1052
	var v1055 int32
	_ = v1055
	var v1057 int32
	_ = v1057
	var v1058 int32
	_ = v1058
	var v1060 int32
	_ = v1060
	var v1061 int32
	_ = v1061
	var v1063 int32
	_ = v1063
	var v1068 int32
	_ = v1068
	var v1069 int32
	_ = v1069
	var v1073 int32
	_ = v1073
	var v1079 int32
	_ = v1079
	var v1080 int32
	_ = v1080
	var v1082 int32
	_ = v1082
	var v1083 int32
	_ = v1083
	var v1088 int32
	_ = v1088
	var v1091 int32
	_ = v1091
	var v1092 int32
	_ = v1092
	var v1098 int32
	_ = v1098
	var v1111 int32
	_ = v1111
	var v1113 int32
	_ = v1113
	var v1116 int32
	_ = v1116
	var v1118 int32
	_ = v1118
	var v1119 int32
	_ = v1119
	var v1121 int32
	_ = v1121
	var v1122 int32
	_ = v1122
	var v1125 int32
	_ = v1125
	var v1127 int32
	_ = v1127
	var v1129 int32
	_ = v1129
	var v1138 int32
	_ = v1138
	var v1147 int32
	_ = v1147
	var v1152 int32
	_ = v1152
	var v1167 int32
	_ = v1167
	var v1173 int32
	_ = v1173
	var v1174 int32
	_ = v1174
	var v1175 int32
	_ = v1175
	var v1179 int32
	_ = v1179
	var v1180 int32
	_ = v1180
	var v1181 int32
	_ = v1181
	var v1184 int32
	_ = v1184
	var v1187 int32
	_ = v1187
	var v1192 int32
	_ = v1192
	var v1193 int32
	_ = v1193
	var v1194 int32
	_ = v1194
	var v1195 int32
	_ = v1195
	var v1198 int32
	_ = v1198
	var v1204 int32
	_ = v1204
	var v1205 int32
	_ = v1205
	var v1206 int32
	_ = v1206
	var v1207 int32
	_ = v1207
	var v1208 int32
	_ = v1208
	var v1211 int32
	_ = v1211
	var v1212 int32
	_ = v1212
	var v1213 int32
	_ = v1213
	var v1216 int32
	_ = v1216
	var v1217 int32
	_ = v1217
	var v1220 int32
	_ = v1220
	var v1221 int32
	_ = v1221
	var v1224 int32
	_ = v1224
	var v1225 int32
	_ = v1225
	var v1231 int32
	_ = v1231
	var v1232 int32
	_ = v1232
	var v1235, v1235__h uint64
	_, _ = v1235, v1235__h
	var v1238 int32
	_ = v1238
	var v1247 int32
	_ = v1247
	var v1248 int32
	_ = v1248
	var v1253 int32
	_ = v1253
	var v1255 int32
	_ = v1255
	var v1261 int32
	_ = v1261
	var v1268 int32
	_ = v1268
	var v1273 int32
	_ = v1273
	var v1274 int32
	_ = v1274
	var v1279 int32
	_ = v1279
	var v1282 int32
	_ = v1282
	var v1286 int32
	_ = v1286
	var v1288 int32
	_ = v1288
	var v1291 int32
	_ = v1291
	var v1295 int32
	_ = v1295
	var v1299 int32
	_ = v1299
	var v1304 int32
	_ = v1304
	var v1307 int32
	_ = v1307
	var v1309 int32
	_ = v1309
	var v1310 int32
	_ = v1310
	var v1311 int32
	_ = v1311
	var v1312 int32
	_ = v1312
	var v1314 int32
	_ = v1314
	var v1315 int32
	_ = v1315
	var v1316 int32
	_ = v1316
	var v1317 int32
	_ = v1317
	var v1318 int32
	_ = v1318
	var v1321 int32
	_ = v1321
	var v1325 int32
	_ = v1325
	var v1328 int32
	_ = v1328
	var v1329 int32
	_ = v1329
	var v1331 int32
	_ = v1331
	var v1332 int32
	_ = v1332
	var v1333 int32
	_ = v1333
	var v1352 int32
	_ = v1352
	var v1367 int32
	_ = v1367
	var v1372 int32
	_ = v1372
	var v1382 int32
	_ = v1382
	var v1387 int32
	_ = v1387
	v5 = int32(0)
	v13, v13__h = 0x0, 0x0
	v14 = m.G0
	v16 = v14 - int32(32)
	m.G0 = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v5
	if l1 == v5 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v16 + int32(32)
	return v1387
L2:
	;
	v1387 = int32(-173)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v24 = F_wolfSSL_Malloc(m, int32(4480))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(0)
L6:
	;
	if v24 == int32(0) {
		v1387 = v5
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v30 = int32(0)
	base.MemoryFill(m, v24, v30, int32(4480))
	if v24 == v30 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v112 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v111 - base.B2i32(v111 != v112)
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v112 < v116 {
		goto L18
	} else {
		goto L19
	}
L9:
	;
	goto L8
L10:
	;
	goto L11
L11:
	;
	base.MemoryFill(m, v24+int32(4), int32(0), int32(4476))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2220, 4))) = int32(10)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2200, 8))) = int64(4294967796)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 28, 4))) = int32(2025223207)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(2)
	v49 = int32(12)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1830, 1))) = uint8(v49)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1765, 1))) = uint8(v49)
	v53 = int32(19)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1700, 1))) = uint8(v53)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1635, 1))) = uint8(v49)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1570, 1))) = uint8(v49)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1505, 1))) = uint8(v49)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1440, 1))) = uint8(v49)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1375, 1))) = uint8(v49)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1310, 1))) = uint8(v49)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1245, 1))) = uint8(v49)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1180, 1))) = uint8(v53)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 746, 1))) = uint8(v49)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 681, 1))) = uint8(v49)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 616, 1))) = uint8(v53)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 551, 1))) = uint8(v49)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 486, 1))) = uint8(v49)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 421, 1))) = uint8(v49)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 356, 1))) = uint8(v49)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 291, 1))) = uint8(v49)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 226, 1))) = uint8(v49)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 161, 1))) = uint8(v49)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 96, 1))) = uint8(v53)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1904, 4))) = v49
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 820, 4))) = v49
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 896, 4))) = v49
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1980, 4))) = v49
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 972, 4))) = v49
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2056, 4))) = v49
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1048, 4))) = v49
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2132, 4))) = v49
	goto L8
L12:
	;
	F_wolfSSL_Free(m, v24)
	mBase = m.M
	v1382 = m.ExcPending
	if v1382 != 0 {
		goto L5
	} else {
		goto L329
	}
L13:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 28, 4))) = v400
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2220, 4))) = v402
	v404 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 161, 1))))
	v405 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2208, 4))) = v404 & v405
	v408 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	v412 = int32(base.Ui32(v408)>>(uint(int32(11))%32)) & v405
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4477, 1))) = uint8(v412)
	v414 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	v419 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4476, 1))))
	v420 = int32(254)
	v422 = int32(base.Ui32(v414)>>(uint(int32(10))%32))&v405 | v419&v420
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4476, 1))) = uint8(v422)
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2212, 1))) = uint8(v424)
	v426 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 354, 1))))
	v429 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4478, 1))))
	v432 = v426&v405 | v429&v420
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4478, 1))) = uint8(v432)
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v434 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2292, 4))) = int32(0)
	goto L13
L15:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2260, 1))) = uint8(v273)
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v277 = v24 + int32(2261)
	if base.Ui32(v275) <= base.Ui32(int32(127)) {
		goto L51
	} else {
		goto L52
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268+v24)), 0, 4))) = int32(-132)
	v1372 = int32(0)
	goto L12
L17:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v249 <= int32(0) {
		goto L14
	} else {
		goto L46
	}
L18:
	;
	if base.Ui32(int32(30)) < base.Ui32(v116) {
		v268 = int32(2256)
		goto L16
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2256, 4))) = int32(0)
	goto L17
L21:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2224, 1))) = uint8(v122)
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v126 = v24 + int32(2225)
	if base.Ui32(v124) <= base.Ui32(int32(127)) {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	v185 = v183 + int32(1)
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if int32(0) < v186 {
		goto L39
	} else {
		goto L40
	}
L23:
	;
	v183 = v147 + int32(1)
	goto L22
L24:
	;
	v183 = v175
	goto L22
L25:
	;
	if v126 == int32(0) {
		v175 = int32(1)
		goto L24
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v124) {
		v147 = int32(4)
		goto L29
	} else {
		goto L30
	}
L28:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))) = uint8(v124)
	v183 = int32(1)
	goto L22
L29:
	;
	if v126 == int32(0) {
		goto L23
	} else {
		goto L35
	}
L30:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v124) {
		v147 = int32(3)
		goto L29
	} else {
		goto L31
	}
L31:
	;
	if base.Ui32(v124) < base.Ui32(int32(256)) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v146 = int32(1)
	goto L34
L33:
	;
	v146 = int32(2)
	goto L34
L34:
	;
	v147 = v146
	goto L29
L35:
	;
	v151 = v147 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))) = uint8(v151)
	v156 = int32(1)
	v157 = v147
	goto L36
L36:
	;
	v159 = int32(255)
	v165 = int32(base.Ui32(v124) >> (uint(v157&v159<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+v156)), 0, 1))) = uint8(v165)
	v167 = int32(1)
	v168 = v156 + v167
	v170 = v157 - v167
	if v170&v159 != 0 {
		v156 = v168
		v157 = v170
		goto L36
	} else {
		goto L38
	}
L37:
	;
	v175 = v168
	goto L24
L38:
	;
	goto L37
L39:
	;
	v199 = int32(0)
	goto L42
L40:
	;
	v222 = v186
	goto L41
L41:
	;
	v229 = v222 + v185
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2256, 4))) = v229
	if int32(0) < v229 {
		goto L17
	} else {
		goto L45
	}
L42:
	;
	v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199+(l0+int32(24)))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199+(v24+int32(2224)+v185))), 0, 1))) = uint8(v210)
	v213 = v199 + int32(1)
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v213 < v214 {
		v199 = v213
		goto L42
	} else {
		goto L44
	}
L43:
	;
	v222 = v214
	goto L41
L44:
	;
	goto L43
L45:
	;
	v1372 = int32(0)
	goto L12
L46:
	;
	if base.Ui32(v249) <= base.Ui32(int32(30)) {
		goto L15
	} else {
		goto L47
	}
L47:
	;
	v268 = int32(2292)
	goto L16
L48:
	;
	v336 = v334 + int32(1)
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if int32(0) < v337 {
		goto L65
	} else {
		goto L66
	}
L49:
	;
	v334 = v298 + int32(1)
	goto L48
L50:
	;
	v334 = v326
	goto L48
L51:
	;
	if v277 == int32(0) {
		v326 = int32(1)
		goto L50
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v275) {
		v298 = int32(4)
		goto L55
	} else {
		goto L56
	}
L54:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 1))) = uint8(v275)
	v334 = int32(1)
	goto L48
L55:
	;
	if v277 == int32(0) {
		goto L49
	} else {
		goto L61
	}
L56:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v275) {
		v298 = int32(3)
		goto L55
	} else {
		goto L57
	}
L57:
	;
	if base.Ui32(v275) < base.Ui32(int32(256)) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v297 = int32(1)
	goto L60
L59:
	;
	v297 = int32(2)
	goto L60
L60:
	;
	v298 = v297
	goto L55
L61:
	;
	v302 = v298 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 1))) = uint8(v302)
	v307 = int32(1)
	v308 = v298
	goto L62
L62:
	;
	v310 = int32(255)
	v316 = int32(base.Ui32(v275) >> (uint(v308&v310<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277+v307)), 0, 1))) = uint8(v316)
	v318 = int32(1)
	v319 = v307 + v318
	v321 = v308 - v318
	if v321&v310 != 0 {
		v307 = v319
		v308 = v321
		goto L62
	} else {
		goto L64
	}
L63:
	;
	v326 = v319
	goto L50
L64:
	;
	goto L63
L65:
	;
	v350 = int32(0)
	goto L68
L66:
	;
	v373 = v337
	goto L67
L67:
	;
	v380 = v373 + v336
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2292, 4))) = v380
	if int32(0) < v380 {
		goto L13
	} else {
		goto L71
	}
L68:
	;
	v361 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350+(l0-int32(-64)))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350+(v24+int32(2260)+v336))), 0, 1))) = uint8(v361)
	v364 = v350 + int32(1)
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v364 < v365 {
		v350 = v364
		goto L68
	} else {
		goto L70
	}
L69:
	;
	v373 = v365
	goto L67
L70:
	;
	goto L69
L71:
	;
	v1372 = int32(0)
	goto L12
L72:
	;
	v486 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 355, 1))))
	if v486&int32(2) != 0 {
		goto L91
	} else {
		goto L92
	}
L73:
	;
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v437 == int32(0) {
		goto L72
	} else {
		goto L76
	}
L74:
	;
	v467 = v434
	goto L75
L75:
	;
	if v467 <= int32(0) {
		goto L72
	} else {
		goto L84
	}
L76:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 36, 4)))
	if v440 < int32(3) {
		goto L72
	} else {
		goto L77
	}
L77:
	;
	v443 = int32(0)
	if base.Ui32(int32(31)) < base.Ui32(v440) {
		v1372 = v443
		goto L12
	} else {
		goto L78
	}
L78:
	;
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 24, 4)))
	v447 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 0, 1))))
	if v447 != int32(2) {
		v1372 = v443
		goto L12
	} else {
		goto L79
	}
L79:
	;
	v452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 1, 1))))
	if v440-int32(2) != v452 {
		v1372 = v443
		goto L12
	} else {
		goto L80
	}
L80:
	;
	v455 = l0 + int32(356)
	if v452 != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	base.MemoryCopy(m, v455, v446+int32(2), v452)
	goto L83
L82:
	;
	goto L83
L83:
	;
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 36, 4)))
	v461 = v459 - int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v461
	v464 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455+v461)), 0, 1))) = uint8(v464)
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v467 = v466
	goto L75
L84:
	;
	if base.Ui32(int32(20)) < base.Ui32(v467) {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v1372 = int32(0)
	goto L12
L86:
	;
	goto L87
L87:
	;
	if v467 != 0 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	base.MemoryCopy(m, v24+int32(4), l0+int32(356), v467)
	goto L90
L89:
	;
	goto L90
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4))) = v467
	goto L72
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2204, 4))) = int32(0)
	goto L93
L92:
	;
	goto L93
L93:
	;
	v491 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v491
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4))) = int32(-173)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = v491
	v501 = F_wolfSSL_i2d_X509_NAME(m, l0+int32(2044), v16+int32(8))
	mBase = m.M
	v502 = m.ExcPending
	if v502 != 0 {
		goto L5
	} else {
		goto L94
	}
L94:
	;
	v504 = v24 + int32(3380)
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	if base.Ui32(int32(1084)) < base.Ui32(v501) {
		goto L96
	} else {
		goto L97
	}
L95:
	;
	if v505 != 0 {
		goto L137
	} else {
		goto L138
	}
L96:
	;
	v509 = int32(-125)
	goto L98
L97:
	;
	v509 = v501
	goto L98
L98:
	;
	if v509 <= int32(0) {
		goto L95
	} else {
		goto L99
	}
L99:
	;
	v513 = v16 + int32(24)
	v516 = int32(0)
	v525 = int32(-140)
	if v505 == v516 {
		v703 = v525
		goto L101
	} else {
		goto L102
	}
L100:
	;
	if v703 <= int32(0) {
		goto L95
	} else {
		goto L135
	}
L101:
	;
	goto L100
L102:
	;
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 0, 4)))
	v530 = v528 + int32(1)
	if base.Ui32(v509) < base.Ui32(v530) {
		v703 = v525
		goto L101
	} else {
		goto L103
	}
L103:
	;
	v533 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505+v528)), 0, 1))))
	if v533 != int32(48) {
		v703 = v525
		goto L101
	} else {
		goto L104
	}
L104:
	;
	v537 = v528 + int32(2)
	if base.Ui32(v509) < base.Ui32(v537) {
		v703 = v525
		goto L101
	} else {
		goto L105
	}
L105:
	;
	v540 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505+v530)), 0, 1))))
	v541 = base.I32_extend8_s(v540)
	if int32(0) <= v541 {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	if base.Ui32(v509) < base.Ui32(v679+v681) {
		v703 = v525
		goto L101
	} else {
		goto L134
	}
L107:
	;
	v679 = v540
	v681 = v537
	goto L106
L108:
	;
	goto L109
L109:
	;
	v545 = v540 & int32(127)
	if v541 != int32(-128) {
		goto L113
	} else {
		goto L114
	}
L110:
	;
	if v663 < int32(0) {
		v703 = v525
		goto L101
	} else {
		goto L132
	}
L111:
	;
	v568 = int32(3)
	v569 = v540 & v568
	if base.Ui32(v568) <= base.Ui32(v545-int32(1)) {
		goto L122
	} else {
		goto L123
	}
L112:
	;
	v564 = v528 + int32(3)
	if base.Ui32(v509) < base.Ui32(v564) {
		v703 = v525
		goto L101
	} else {
		goto L120
	}
L113:
	;
	if v545 == int32(1) {
		goto L112
	} else {
		goto L116
	}
L114:
	;
	v558 = v516
	goto L115
L115:
	;
	v559 = v537 + v545
	if base.Ui32(v509) < base.Ui32(v559) {
		v703 = v525
		goto L101
	} else {
		goto L118
	}
L116:
	;
	if base.Ui32(int32(4)) < base.Ui32(v545) {
		v703 = v525
		goto L101
	} else {
		goto L117
	}
L117:
	;
	v558 = int32(1) << (uint(v545<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L115
L118:
	;
	if v545 != 0 {
		v566 = v558
		v567 = v559
		goto L111
	} else {
		goto L119
	}
L119:
	;
	v663 = int32(0)
	v665 = v537
	v668 = v558
	goto L110
L120:
	;
	v566 = int32(128)
	v567 = v564
	goto L111
L121:
	;
	v663 = v650
	v665 = v567
	v668 = v566
	goto L110
L122:
	;
	v576 = v540 & int32(124)
	v579 = v528 + v576 + int32(2)
	v584 = v576
	goto L125
L123:
	;
	v615 = int32(0)
	v617 = v537
	goto L124
L124:
	;
	v625 = v505 + v617
	v629 = v615
	v635 = v569
	goto L129
L125:
	;
	v594 = v584 - int32(4)
	if v594 != 0 {
		v584 = v594
		goto L125
	} else {
		goto L127
	}
L126:
	;
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505+v579-int32(4))), 0, 4)))
	v604 = int32(8)
	v608 = int32(base.Ui32((v598^base.I32_rotr(v598, int32(16)))&int32(-16711936))>>(uint(v604)%32)) ^ base.I32_rotr(v598, v604)
	if v569 == int32(0) {
		v650 = v608
		goto L121
	} else {
		goto L128
	}
L127:
	;
	goto L126
L128:
	;
	v615 = v608
	v617 = v579
	goto L124
L129:
	;
	v638 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 0, 1))))
	v641 = v638 | v629<<(uint(int32(8))%32)
	v642 = int32(1)
	v645 = v635 - v642
	if v645 != 0 {
		v625 = v625 + v642
		v629 = v641
		v635 = v645
		goto L129
	} else {
		goto L131
	}
L130:
	;
	v650 = v641
	goto L121
L131:
	;
	goto L130
L132:
	;
	if base.Ui32(v663) < base.Ui32(v668) {
		v703 = v525
		goto L101
	} else {
		goto L133
	}
L133:
	;
	v679 = v663
	v681 = v665
	goto L106
L134:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(28))), 0, 4))) = v679
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 0, 4))) = v681
	v703 = v679
	goto L101
L135:
	;
	v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	if v707 == int32(0) {
		goto L95
	} else {
		goto L136
	}
L136:
	;
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4)))
	base.MemoryCopy(m, v504, v505+v710, v707)
	goto L95
L137:
	;
	F_wolfSSL_Free(m, v505)
	mBase = m.M
	v715 = m.ExcPending
	if v715 != 0 {
		goto L5
	} else {
		goto L140
	}
L138:
	;
	goto L139
L139:
	;
	v716 = int32(0)
	v717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	if v717 < v716 {
		v1372 = v716
		goto L12
	} else {
		goto L141
	}
L140:
	;
	goto L139
L141:
	;
	v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2204, 4)))
	if v720 != 0 {
		goto L143
	} else {
		goto L144
	}
L142:
	;
	v956 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4472, 4))) = v956
	v959 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v959 == int32(826901527) {
		v1088 = int32(0)
		goto L196
	} else {
		goto L197
	}
L143:
	;
	base.MemoryCopy(m, v24+int32(2296), v504, int32(1084))
	v954 = v716
	goto L142
L144:
	;
	goto L145
L145:
	;
	v725 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v725
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4))) = int32(-173)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = v725
	v735 = F_wolfSSL_i2d_X509_NAME(m, l0+int32(752), v16+int32(8))
	mBase = m.M
	v736 = m.ExcPending
	if v736 != 0 {
		goto L5
	} else {
		goto L146
	}
L146:
	;
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	if base.Ui32(int32(1084)) < base.Ui32(v735) {
		goto L148
	} else {
		goto L149
	}
L147:
	;
	if v737 != 0 {
		goto L189
	} else {
		goto L190
	}
L148:
	;
	v741 = int32(-125)
	goto L150
L149:
	;
	v741 = v735
	goto L150
L150:
	;
	if v741 <= int32(0) {
		goto L147
	} else {
		goto L151
	}
L151:
	;
	v745 = v16 + int32(24)
	v748 = int32(0)
	v757 = int32(-140)
	if v737 == v748 {
		v935 = v757
		goto L153
	} else {
		goto L154
	}
L152:
	;
	if v935 <= int32(0) {
		goto L147
	} else {
		goto L187
	}
L153:
	;
	goto L152
L154:
	;
	v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v745)), 0, 4)))
	v762 = v760 + int32(1)
	if base.Ui32(v741) < base.Ui32(v762) {
		v935 = v757
		goto L153
	} else {
		goto L155
	}
L155:
	;
	v765 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737+v760)), 0, 1))))
	if v765 != int32(48) {
		v935 = v757
		goto L153
	} else {
		goto L156
	}
L156:
	;
	v769 = v760 + int32(2)
	if base.Ui32(v741) < base.Ui32(v769) {
		v935 = v757
		goto L153
	} else {
		goto L157
	}
L157:
	;
	v772 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737+v762)), 0, 1))))
	v773 = base.I32_extend8_s(v772)
	if int32(0) <= v773 {
		goto L159
	} else {
		goto L160
	}
L158:
	;
	if base.Ui32(v741) < base.Ui32(v911+v913) {
		v935 = v757
		goto L153
	} else {
		goto L186
	}
L159:
	;
	v911 = v772
	v913 = v769
	goto L158
L160:
	;
	goto L161
L161:
	;
	v777 = v772 & int32(127)
	if v773 != int32(-128) {
		goto L165
	} else {
		goto L166
	}
L162:
	;
	if v895 < int32(0) {
		v935 = v757
		goto L153
	} else {
		goto L184
	}
L163:
	;
	v800 = int32(3)
	v801 = v772 & v800
	if base.Ui32(v800) <= base.Ui32(v777-int32(1)) {
		goto L174
	} else {
		goto L175
	}
L164:
	;
	v796 = v760 + int32(3)
	if base.Ui32(v741) < base.Ui32(v796) {
		v935 = v757
		goto L153
	} else {
		goto L172
	}
L165:
	;
	if v777 == int32(1) {
		goto L164
	} else {
		goto L168
	}
L166:
	;
	v790 = v748
	goto L167
L167:
	;
	v791 = v769 + v777
	if base.Ui32(v741) < base.Ui32(v791) {
		v935 = v757
		goto L153
	} else {
		goto L170
	}
L168:
	;
	if base.Ui32(int32(4)) < base.Ui32(v777) {
		v935 = v757
		goto L153
	} else {
		goto L169
	}
L169:
	;
	v790 = int32(1) << (uint(v777<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L167
L170:
	;
	if v777 != 0 {
		v798 = v790
		v799 = v791
		goto L163
	} else {
		goto L171
	}
L171:
	;
	v895 = int32(0)
	v897 = v769
	v900 = v790
	goto L162
L172:
	;
	v798 = int32(128)
	v799 = v796
	goto L163
L173:
	;
	v895 = v882
	v897 = v799
	v900 = v798
	goto L162
L174:
	;
	v808 = v772 & int32(124)
	v811 = v760 + v808 + int32(2)
	v816 = v808
	goto L177
L175:
	;
	v847 = int32(0)
	v849 = v769
	goto L176
L176:
	;
	v857 = v737 + v849
	v861 = v847
	v867 = v801
	goto L181
L177:
	;
	v826 = v816 - int32(4)
	if v826 != 0 {
		v816 = v826
		goto L177
	} else {
		goto L179
	}
L178:
	;
	v830 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737+v811-int32(4))), 0, 4)))
	v836 = int32(8)
	v840 = int32(base.Ui32((v830^base.I32_rotr(v830, int32(16)))&int32(-16711936))>>(uint(v836)%32)) ^ base.I32_rotr(v830, v836)
	if v801 == int32(0) {
		v882 = v840
		goto L173
	} else {
		goto L180
	}
L179:
	;
	goto L178
L180:
	;
	v847 = v840
	v849 = v811
	goto L176
L181:
	;
	v870 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 0, 1))))
	v873 = v870 | v861<<(uint(int32(8))%32)
	v874 = int32(1)
	v877 = v867 - v874
	if v877 != 0 {
		v857 = v857 + v874
		v861 = v873
		v867 = v877
		goto L181
	} else {
		goto L183
	}
L182:
	;
	v882 = v873
	goto L173
L183:
	;
	goto L182
L184:
	;
	if base.Ui32(v895) < base.Ui32(v900) {
		v935 = v757
		goto L153
	} else {
		goto L185
	}
L185:
	;
	v911 = v895
	v913 = v897
	goto L158
L186:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(28))), 0, 4))) = v911
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v745)), 0, 4))) = v913
	v935 = v911
	goto L153
L187:
	;
	v939 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	if v939 == int32(0) {
		goto L147
	} else {
		goto L188
	}
L188:
	;
	v944 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4)))
	base.MemoryCopy(m, v24+int32(2296), v737+v944, v939)
	goto L147
L189:
	;
	F_wolfSSL_Free(m, v737)
	mBase = m.M
	v949 = m.ExcPending
	if v949 != 0 {
		goto L5
	} else {
		goto L192
	}
L190:
	;
	goto L191
L191:
	;
	v950 = int32(0)
	v951 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	if v951 < v950 {
		v1372 = v950
		goto L12
	} else {
		goto L193
	}
L192:
	;
	goto L191
L193:
	;
	v954 = v950
	goto L142
L194:
	;
	if v1091 != 0 {
		goto L325
	} else {
		goto L326
	}
L195:
	;
	v1208 = int32(0)
	v1211 = F_wc_InitRng(m, v16+int32(8))
	mBase = m.M
	v1212 = m.ExcPending
	if v1212 != 0 {
		goto L5
	} else {
		goto L279
	}
L196:
	;
	v1091 = F_wolfSSL_Malloc(m, int32(8272))
	mBase = m.M
	v1092 = m.ExcPending
	if v1092 != 0 {
		goto L5
	} else {
		goto L243
	}
L197:
	;
	if v959 != int32(2025223203) {
		v1372 = v954
		goto L12
	} else {
		goto L198
	}
L198:
	;
	v965 = F_wolfSSL_Malloc(m, int32(16508))
	mBase = m.M
	v966 = m.ExcPending
	if v966 != 0 {
		goto L5
	} else {
		goto L199
	}
L199:
	;
	if v965 == int32(0) {
		goto L200
	} else {
		goto L201
	}
L200:
	;
	v1372 = v954
	goto L12
L201:
	;
	goto L202
L202:
	;
	v969 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	if v965 == int32(0) {
		goto L204
	} else {
		goto L205
	}
L203:
	;
	if v1011 != 0 {
		goto L210
	} else {
		goto L211
	}
L204:
	;
	v1011 = int32(-173)
	goto L203
L205:
	;
	goto L206
L206:
	;
	v975 = int32(0)
	base.MemoryFill(m, v965, v975, int32(16508))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v965)), 16480, 4))) = v969
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v965)), 16488, 4))) = int32(-1)
	v982 = v965 + int32(2060)
	v987 = F_sp_init_multi(m, v965, v982, v975, v975, v975, v975)
	mBase = m.M
	if v987 != 0 {
		v1006 = v987
		goto L207
	} else {
		goto L208
	}
L207:
	;
	v1011 = v1006
	goto L203
L208:
	;
	v988 = int32(0)
	v1001 = F_sp_init_multi(m, v965+int32(4120), v965+int32(6180), v965+int32(8240), v965+int32(10300), v965+int32(12360), v965+int32(14420))
	mBase = m.M
	if v1001 == v988 {
		v1006 = v988
		goto L207
	} else {
		goto L209
	}
L209:
	;
	F_sp_clear(m, v965)
	mBase = m.M
	F_sp_clear(m, v982)
	mBase = m.M
	v1006 = v1001
	goto L207
L210:
	;
	F_wolfSSL_Free(m, v965)
	mBase = m.M
	v1013 = m.ExcPending
	if v1013 != 0 {
		goto L5
	} else {
		goto L213
	}
L211:
	;
	goto L212
L212:
	;
	v1014 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v1017 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v1018 = int32(0)
	v1021 = m.G0
	v1023 = v1021 - int32(16)
	m.G0 = v1023
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1023)), 12, 4))) = v1018
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1023)), 8, 4))) = v1018
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1023)), 4, 4))) = v1018
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1023)), 0, 4))) = v1018
	if v965 == v1018 {
		goto L216
	} else {
		goto L217
	}
L213:
	;
	v1372 = v1011
	goto L12
L214:
	;
	if v1073 != 0 {
		goto L237
	} else {
		goto L238
	}
L215:
	;
	m.G0 = v1023 + int32(16)
	goto L214
L216:
	;
	v1073 = int32(-173)
	goto L215
L217:
	;
	goto L218
L218:
	;
	v1042 = F_wc_RsaPublicKeyDecode_ex(m, v1014, v16+int32(4), v1017, v1023+int32(12), v1023+int32(4), v1023+int32(8), v1023)
	mBase = m.M
	if v1042 != 0 {
		v1073 = v1042
		goto L215
	} else {
		goto L219
	}
L219:
	;
	v1043 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1023)), 12, 4)))
	if v1043 == int32(0) {
		goto L220
	} else {
		goto L221
	}
L220:
	;
	v1073 = int32(-173)
	goto L215
L221:
	;
	goto L222
L222:
	;
	v1048 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1023)), 8, 4)))
	if v1048 == int32(0) {
		v1073 = int32(-173)
		goto L215
	} else {
		goto L223
	}
L223:
	;
	v1051 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1023)), 0, 4)))
	v1052 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1023)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v965)), 16488, 4))) = int32(0)
	v1055 = F_sp_init(m, v965)
	mBase = m.M
	if v1055 != 0 {
		goto L224
	} else {
		goto L225
	}
L224:
	;
	v1073 = int32(-110)
	goto L215
L225:
	;
	goto L226
L226:
	;
	v1057 = int32(-142)
	v1058 = F_sp_read_unsigned_bin(m, v965, v1043, v1052)
	mBase = m.M
	if v1058 != 0 {
		goto L228
	} else {
		goto L229
	}
L227:
	;
	F_sp_clear(m, v1068)
	mBase = m.M
	v1073 = v1069
	goto L215
L228:
	;
	v1068 = v965
	v1069 = v1057
	goto L227
L229:
	;
	goto L230
L230:
	;
	v1060 = v965 + int32(2060)
	v1061 = F_sp_init(m, v1060)
	mBase = m.M
	if v1061 != 0 {
		goto L231
	} else {
		goto L232
	}
L231:
	;
	v1068 = v965
	v1069 = int32(-110)
	goto L227
L232:
	;
	goto L233
L233:
	;
	v1063 = F_sp_read_unsigned_bin(m, v1060, v1048, v1051)
	mBase = m.M
	if v1063 == int32(0) {
		goto L234
	} else {
		goto L235
	}
L234:
	;
	v1073 = int32(0)
	goto L215
L235:
	;
	goto L236
L236:
	;
	F_sp_clear(m, v965)
	mBase = m.M
	v1068 = v1060
	v1069 = v1057
	goto L227
L237:
	;
	v1079 = F_wc_FreeRsaKey(m, v965)
	mBase = m.M
	v1080 = m.ExcPending
	if v1080 != 0 {
		goto L5
	} else {
		goto L240
	}
L238:
	;
	goto L239
L239:
	;
	v1083 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v1083 == int32(826901527) {
		v1088 = v965
		goto L196
	} else {
		goto L242
	}
L240:
	;
	F_wolfSSL_Free(m, v965)
	mBase = m.M
	v1082 = m.ExcPending
	if v1082 != 0 {
		goto L5
	} else {
		goto L241
	}
L241:
	;
	v1372 = v1073
	goto L12
L242:
	;
	v1204 = v965
	v1205 = v965
	v1206 = int32(13)
	v1207 = int32(0)
	goto L195
L243:
	;
	if v1091 == int32(0) {
		v1372 = v954
		goto L12
	} else {
		goto L244
	}
L244:
	;
	if v1091 == int32(0) {
		goto L246
	} else {
		goto L247
	}
L245:
	;
	if v1116 != 0 {
		goto L252
	} else {
		goto L253
	}
L246:
	;
	v1116 = int32(-173)
	goto L245
L247:
	;
	goto L248
L248:
	;
	v1098 = int32(0)
	base.MemoryFill(m, v1091, v1098, int32(8272))
	v1111 = F_sp_init_multi(m, v1091+int32(6208), v1091+int32(24), v1091+int32(2084), v1091+int32(4144), v1098, v1098)
	mBase = m.M
	if v1111 != 0 {
		goto L249
	} else {
		goto L250
	}
L249:
	;
	v1116 = int32(-125)
	goto L245
L250:
	;
	goto L251
L251:
	;
	v1113 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1091)), 20, 4))) = v1113
	v1116 = v1113
	goto L245
L252:
	;
	F_wolfSSL_Free(m, v1091)
	mBase = m.M
	v1118 = m.ExcPending
	if v1118 != 0 {
		goto L5
	} else {
		goto L255
	}
L253:
	;
	goto L254
L254:
	;
	v1119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v1121 = v16 + int32(4)
	v1122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v1125 = m.G0
	v1127 = v1125 - int32(240)
	m.G0 = v1127
	v1129 = int32(-173)
	if v1119 == int32(0) {
		v1198 = v1129
		goto L257
	} else {
		goto L258
	}
L255:
	;
	v1372 = v1116
	goto L12
L256:
	;
	if v1198 != 0 {
		goto L194
	} else {
		goto L277
	}
L257:
	;
	m.G0 = v1127 + int32(240)
	goto L256
L258:
	;
	if v1121 == int32(0) {
		v1198 = v1129
		goto L257
	} else {
		goto L259
	}
L259:
	;
	if v1091 == int32(0) {
		v1198 = v1129
		goto L257
	} else {
		goto L260
	}
L260:
	;
	if v1122 == int32(0) {
		v1198 = v1129
		goto L257
	} else {
		goto L261
	}
L261:
	;
	v1138 = int32(0)
	base.MemoryFill(m, v1127, v1138, int32(168))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127)), 100, 4))) = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127)), 68, 4))) = int32(7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127)), 64, 4))) = int32(15937998)
	v1147 = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127)), 80, 1))) = uint8(v1147)
	v1152 = F_GetASN_Items(m, int32(15940080), v1127, v1147, int32(1), v1119, v1121, v1122)
	mBase = m.M
	if v1152 == v1138 {
		goto L263
	} else {
		goto L264
	}
L262:
	;
	v1175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1174)), 25, 1))))
	if v1175 == int32(0) {
		goto L269
	} else {
		goto L270
	}
L263:
	;
	v1173 = v1127 + int32(140)
	v1174 = v1127 + int32(84)
	goto L262
L264:
	;
	goto L265
L265:
	;
	base.MemoryFill(m, v1127, int32(0), int32(224))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127)), 128, 4))) = int32(3)
	v1167 = F_GetASN_Items(m, int32(15940048), v1127, int32(8), int32(1), v1119, v1121, v1122)
	mBase = m.M
	if v1167 != 0 {
		goto L266
	} else {
		goto L267
	}
L266:
	;
	v1198 = int32(-140)
	goto L257
L267:
	;
	goto L268
L268:
	;
	v1173 = v1127 + int32(196)
	v1174 = v1127 + int32(112)
	goto L262
L269:
	;
	v1198 = int32(-140)
	goto L257
L270:
	;
	goto L271
L271:
	;
	v1179 = int32(-144)
	v1180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1174)), 20, 4)))
	v1181 = int32(0)
	v1184 = F_wc_ecc_get_oid(m, v1180, v1181, v1127+int32(236))
	mBase = m.M
	if v1184 < v1181 {
		v1198 = v1179
		goto L257
	} else {
		goto L272
	}
L272:
	;
	v1187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127)), 236, 4)))
	if v1187 == int32(0) {
		v1198 = v1179
		goto L257
	} else {
		goto L273
	}
L273:
	;
	v1192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1173)), 8, 4)))
	v1193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1173)), 12, 4)))
	v1194 = F_wc_ecc_import_x963_ex(m, v1192, v1193, v1091, v1184)
	mBase = m.M
	if v1194 != 0 {
		goto L274
	} else {
		goto L275
	}
L274:
	;
	v1195 = int32(-171)
	goto L276
L275:
	;
	v1195 = int32(0)
	goto L276
L276:
	;
	v1198 = v1195
	goto L257
L277:
	;
	v1204 = v1088
	v1205 = v1091
	v1206 = int32(12)
	v1207 = v1091
	goto L195
L278:
	;
	v1325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v1325 == int32(2025223203) {
		goto L309
	} else {
		goto L310
	}
L279:
	;
	if v1211 != 0 {
		v1321 = v1208
		goto L278
	} else {
		goto L280
	}
L280:
	;
	v1213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v1216 = F_wc_MakeCert_ex(m, v24, l1, v1213, v1206, v1205, v16+int32(8))
	mBase = m.M
	v1217 = m.ExcPending
	if v1217 != 0 {
		goto L5
	} else {
		goto L281
	}
L281:
	;
	v1220 = F_wc_FreeRng(m, v16+int32(8))
	mBase = m.M
	v1221 = m.ExcPending
	if v1221 != 0 {
		goto L5
	} else {
		goto L282
	}
L282:
	;
	if v1216 <= int32(0) {
		v1321 = v1208
		goto L278
	} else {
		goto L283
	}
L283:
	;
	v1224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v1224 != 0 {
		goto L284
	} else {
		goto L285
	}
L284:
	;
	if l3 != 0 {
		goto L304
	} else {
		goto L305
	}
L285:
	;
	v1225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4)))
	if base.Ui32(int32(31)) < base.Ui32(v1225-int32(1)) {
		goto L284
	} else {
		goto L286
	}
L286:
	;
	v1231 = F_wolfSSL_Malloc(m, int32(44))
	mBase = m.M
	v1232 = m.ExcPending
	if v1232 != 0 {
		goto L5
	} else {
		goto L287
	}
L287:
	;
	if v1231 == int32(0) {
		v1321 = v1208
		goto L278
	} else {
		goto L288
	}
L288:
	;
	v1235, v1235__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1231, int32(16), v1235, v1235__h)
	v1238 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1231)), 40, 4))) = v1238
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1231)), 32, 8))) = int64(0)
	base.Simd_p_v128_store(m, v1231, v1238, v13, v13__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1231)), 28, 4))) = int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1231)), 24, 4))) = v1231
	v1247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4)))
	v1248 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1231)), 0, 1))) = uint8(v1248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1231)), 36, 4))) = v1247 + v1248
	v1253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1231)), 1, 1))) = uint8(v1253)
	v1255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4)))
	if v1255 != 0 {
		goto L289
	} else {
		goto L290
	}
L289:
	;
	base.MemoryCopy(m, v1231+int32(2), v24+int32(4), v1255)
	goto L291
L290:
	;
	goto L291
L291:
	;
	v1261 = int32(0)
	if l0 == v1261 {
		v1295 = v1261
		goto L293
	} else {
		goto L294
	}
L292:
	;
	F_wolfSSL_ASN1_INTEGER_free(m, v1231)
	mBase = m.M
	v1299 = m.ExcPending
	if v1299 != 0 {
		goto L5
	} else {
		goto L302
	}
L293:
	;
	goto L292
L294:
	;
	if v1231 == int32(0) {
		v1295 = v1261
		goto L293
	} else {
		goto L295
	}
L295:
	;
	v1268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1231)), 36, 4)))
	if base.Ui32(v1268-int32(32)) < base.Ui32(int32(-29)) {
		v1295 = v1261
		goto L293
	} else {
		goto L296
	}
L296:
	;
	v1273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1231)), 24, 4)))
	v1274 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1273)), 0, 1))))
	if v1274 != int32(2) {
		v1295 = v1261
		goto L293
	} else {
		goto L297
	}
L297:
	;
	v1279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1273)), 1, 1))))
	if v1268-int32(2) != v1279 {
		v1295 = v1261
		goto L293
	} else {
		goto L298
	}
L298:
	;
	v1282 = l0 + int32(356)
	if v1279 != 0 {
		goto L299
	} else {
		goto L300
	}
L299:
	;
	base.MemoryCopy(m, v1282, v1273+int32(2), v1279)
	goto L301
L300:
	;
	goto L301
L301:
	;
	v1286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1231)), 36, 4)))
	v1288 = v1286 - int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v1288
	v1291 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1288+v1282)), 0, 1))) = uint8(v1291)
	v1295 = int32(1)
	goto L293
L302:
	;
	if v1295 == int32(0) {
		v1321 = v1208
		goto L278
	} else {
		goto L303
	}
L303:
	;
	goto L284
L304:
	;
	v1304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v1304 == int32(0) {
		v1321 = v1208
		goto L278
	} else {
		goto L307
	}
L305:
	;
	v1318 = v1216
	goto L306
L306:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v1318
	v1321 = int32(1)
	goto L278
L307:
	;
	v1307 = int32(0)
	v1309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v1310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v1311 = F_AddSignature(m, v1307, v1216, v1307, v1309, v1310)
	mBase = m.M
	v1312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v1312 < v1311 {
		v1321 = v1208
		goto L278
	} else {
		goto L308
	}
L308:
	;
	v1314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v1315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v1316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v1317 = F_AddSignature(m, l1, v1216, v1314, v1315, v1316)
	mBase = m.M
	v1318 = v1317
	goto L306
L309:
	;
	v1328 = F_wc_FreeRsaKey(m, v1204)
	mBase = m.M
	v1329 = m.ExcPending
	if v1329 != 0 {
		goto L5
	} else {
		goto L312
	}
L310:
	;
	v1333 = v1325
	goto L311
L311:
	;
	if v1333 != int32(826901527) {
		v1372 = v1321
		goto L12
	} else {
		goto L317
	}
L312:
	;
	if v1204 != 0 {
		goto L313
	} else {
		goto L314
	}
L313:
	;
	F_wolfSSL_Free(m, v1204)
	mBase = m.M
	v1331 = m.ExcPending
	if v1331 != 0 {
		goto L5
	} else {
		goto L316
	}
L314:
	;
	goto L315
L315:
	;
	v1332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	v1333 = v1332
	goto L311
L316:
	;
	goto L315
L317:
	;
	if v1207 != 0 {
		goto L319
	} else {
		goto L320
	}
L318:
	;
	if v1207 == int32(0) {
		v1372 = v1321
		goto L12
	} else {
		goto L322
	}
L319:
	;
	F_sp_clear(m, v1207+int32(24))
	mBase = m.M
	F_sp_clear(m, v1207+int32(2084))
	mBase = m.M
	F_sp_clear(m, v1207+int32(4144))
	mBase = m.M
	F_sp_forcezero(m, v1207+int32(6208))
	mBase = m.M
	goto L321
L320:
	;
	goto L321
L321:
	;
	goto L318
L322:
	;
	F_wolfSSL_Free(m, v1207)
	mBase = m.M
	v1352 = m.ExcPending
	if v1352 != 0 {
		goto L5
	} else {
		goto L323
	}
L323:
	;
	v1372 = v1321
	goto L12
L324:
	;
	F_wolfSSL_Free(m, v1091)
	mBase = m.M
	v1367 = m.ExcPending
	if v1367 != 0 {
		goto L5
	} else {
		goto L328
	}
L325:
	;
	F_sp_clear(m, v1091+int32(24))
	mBase = m.M
	F_sp_clear(m, v1091+int32(2084))
	mBase = m.M
	F_sp_clear(m, v1091+int32(4144))
	mBase = m.M
	F_sp_forcezero(m, v1091+int32(6208))
	mBase = m.M
	goto L327
L326:
	;
	goto L327
L327:
	;
	goto L324
L328:
	;
	v1372 = v1198
	goto L12
L329:
	;
	v1387 = v1372
	goto L1
}
