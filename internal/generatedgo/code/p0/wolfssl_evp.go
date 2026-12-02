package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_EVP_CIPHER_CTX_cleanup(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	if l0 != 0 {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
		if base.B2i32(base.Ui32(int32(9)) <= base.Ui32(v6-int32(1)))&base.B2i32(base.Ui32(int32(2)) < base.Ui32(v6-int32(21))) == int32(0) {
			v19 = l0 + int32(32)
			if v19 != 0 {
				v22 = base.AtomicFence(m)
				v24 = v19 & int32(3)
				if v24 == int32(0) {
					base.MemoryFill(m, v19, int32(0), int32(336))
				} else {
					v31 = int32(4) - v24
					if v31 != 0 {
						base.MemoryFill(m, v19, int32(0), v31)
					} else {
					}
					v34 = v19 + v31
					v35 = int32(0)
					base.MemoryFill(m, v34, v35, int32(332))
					if v24 == v35 {
					} else {
						if v24 == int32(0) {
						} else {
							base.MemoryFill(m, v34+int32(332), int32(0), v24)
						}
					}
				}
				v48 = base.AtomicFence(m)
			} else {
			}
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v52 & int32(-1025)
		} else {
		}
		v56 = int32(255)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))) = uint8(v56)
		v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
		if v58 != 0 {
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v60 = base.AtomicFence(m)
			if v58&int32(3) == int32(0) {
				v109 = v59
				v110 = v58
				if base.Ui32(int32(4)) <= base.Ui32(v109) {
					v116 = v109 & int32(-4)
					if v116 != 0 {
						base.MemoryFill(m, v110, int32(0), v116)
					} else {
					}
					v122 = v109 & int32(3)
					v123 = v110 + v116
				} else {
					v122 = v109
					v123 = v110
				}
				if v122 == int32(0) {
				} else {
					if v122 == int32(0) {
					} else {
						base.MemoryFill(m, v123, int32(0), v122)
					}
				}
				v131 = base.AtomicFence(m)
			} else {
				if v59 == int32(0) {
				} else {
					v67 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))) = uint8(v67)
					v69 = int32(1)
					v70 = v59 - v69
					v72 = v58 + v69
					if v72&int32(3) == v67 {
						v109 = v70
						v110 = v72
						if base.Ui32(int32(4)) <= base.Ui32(v109) {
							v116 = v109 & int32(-4)
							if v116 != 0 {
								base.MemoryFill(m, v110, int32(0), v116)
							} else {
							}
							v122 = v109 & int32(3)
							v123 = v110 + v116
						} else {
							v122 = v109
							v123 = v110
						}
						if v122 == int32(0) {
						} else {
							if v122 == int32(0) {
							} else {
								base.MemoryFill(m, v123, int32(0), v122)
							}
						}
						v131 = base.AtomicFence(m)
					} else {
						if v70 == int32(0) {
						} else {
							v79 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 1, 1))) = uint8(v79)
							v81 = int32(2)
							v82 = v59 - v81
							v84 = v58 + v81
							if v84&int32(3) == v79 {
								v109 = v82
								v110 = v84
								if base.Ui32(int32(4)) <= base.Ui32(v109) {
									v116 = v109 & int32(-4)
									if v116 != 0 {
										base.MemoryFill(m, v110, int32(0), v116)
									} else {
									}
									v122 = v109 & int32(3)
									v123 = v110 + v116
								} else {
									v122 = v109
									v123 = v110
								}
								if v122 == int32(0) {
								} else {
									if v122 == int32(0) {
									} else {
										base.MemoryFill(m, v123, int32(0), v122)
									}
								}
								v131 = base.AtomicFence(m)
							} else {
								if v82 == int32(0) {
								} else {
									v91 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 2, 1))) = uint8(v91)
									v93 = int32(3)
									v94 = v59 - v93
									v96 = v58 + v93
									if v96&v93 == v91 {
										v109 = v94
										v110 = v96
										if base.Ui32(int32(4)) <= base.Ui32(v109) {
											v116 = v109 & int32(-4)
											if v116 != 0 {
												base.MemoryFill(m, v110, int32(0), v116)
											} else {
											}
											v122 = v109 & int32(3)
											v123 = v110 + v116
										} else {
											v122 = v109
											v123 = v110
										}
										if v122 == int32(0) {
										} else {
											if v122 == int32(0) {
											} else {
												base.MemoryFill(m, v123, int32(0), v122)
											}
										}
										v131 = base.AtomicFence(m)
									} else {
										if v94 == int32(0) {
										} else {
											v103 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 3, 1))) = uint8(v103)
											v105 = int32(4)
											v109 = v59 - v105
											v110 = v58 + v105
											if base.Ui32(int32(4)) <= base.Ui32(v109) {
												v116 = v109 & int32(-4)
												if v116 != 0 {
													base.MemoryFill(m, v110, int32(0), v116)
												} else {
												}
												v122 = v109 & int32(3)
												v123 = v110 + v116
											} else {
												v122 = v109
												v123 = v110
											}
											if v122 == int32(0) {
											} else {
												if v122 == int32(0) {
												} else {
													base.MemoryFill(m, v123, int32(0), v122)
												}
											}
											v131 = base.AtomicFence(m)
										}
									}
								}
							}
						}
					}
				}
			}
			v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
			if v136 != 0 {
				F_wolfSSL_Free(m, v136)
				mBase = m.M
				v140 = m.ExcPending
				if v140 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
					v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 4)))
					if v149 != 0 {
						F_wolfSSL_Free(m, v149)
						mBase = m.M
						v151 = m.ExcPending
						if v151 != 0 {
							return int32(0)
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 8))) = int64(0)
							v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
							if v154 != 0 {
								F_wolfSSL_Free(m, v154)
								mBase = m.M
								v156 = m.ExcPending
								if v156 != 0 {
									return int32(0)
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 8))) = int64(0)
									v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 1))))
									v161 = v159 & int32(252)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 1))) = uint8(v161)
									return int32(1)
								}
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 8))) = int64(0)
								v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 1))))
								v161 = v159 & int32(252)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 1))) = uint8(v161)
								return int32(1)
							}
						}
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 8))) = int64(0)
						v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
						if v154 != 0 {
							F_wolfSSL_Free(m, v154)
							mBase = m.M
							v156 = m.ExcPending
							if v156 != 0 {
								return int32(0)
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 8))) = int64(0)
								v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 1))))
								v161 = v159 & int32(252)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 1))) = uint8(v161)
								return int32(1)
							}
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 8))) = int64(0)
							v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 1))))
							v161 = v159 & int32(252)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 1))) = uint8(v161)
							return int32(1)
						}
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
				v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 4)))
				if v149 != 0 {
					F_wolfSSL_Free(m, v149)
					mBase = m.M
					v151 = m.ExcPending
					if v151 != 0 {
						return int32(0)
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 8))) = int64(0)
						v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
						if v154 != 0 {
							F_wolfSSL_Free(m, v154)
							mBase = m.M
							v156 = m.ExcPending
							if v156 != 0 {
								return int32(0)
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 8))) = int64(0)
								v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 1))))
								v161 = v159 & int32(252)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 1))) = uint8(v161)
								return int32(1)
							}
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 8))) = int64(0)
							v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 1))))
							v161 = v159 & int32(252)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 1))) = uint8(v161)
							return int32(1)
						}
					}
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 8))) = int64(0)
					v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
					if v154 != 0 {
						F_wolfSSL_Free(m, v154)
						mBase = m.M
						v156 = m.ExcPending
						if v156 != 0 {
							return int32(0)
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 8))) = int64(0)
							v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 1))))
							v161 = v159 & int32(252)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 1))) = uint8(v161)
							return int32(1)
						}
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 8))) = int64(0)
						v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 1))))
						v161 = v159 & int32(252)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 1))) = uint8(v161)
						return int32(1)
					}
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
			v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 4)))
			if v149 != 0 {
				F_wolfSSL_Free(m, v149)
				mBase = m.M
				v151 = m.ExcPending
				if v151 != 0 {
					return int32(0)
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 8))) = int64(0)
					v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
					if v154 != 0 {
						F_wolfSSL_Free(m, v154)
						mBase = m.M
						v156 = m.ExcPending
						if v156 != 0 {
							return int32(0)
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 8))) = int64(0)
							v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 1))))
							v161 = v159 & int32(252)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 1))) = uint8(v161)
							return int32(1)
						}
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 8))) = int64(0)
						v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 1))))
						v161 = v159 & int32(252)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 1))) = uint8(v161)
						return int32(1)
					}
				}
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 8))) = int64(0)
				v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
				if v154 != 0 {
					F_wolfSSL_Free(m, v154)
					mBase = m.M
					v156 = m.ExcPending
					if v156 != 0 {
						return int32(0)
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 8))) = int64(0)
						v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 1))))
						v161 = v159 & int32(252)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 1))) = uint8(v161)
						return int32(1)
					}
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 8))) = int64(0)
					v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 1))))
					v161 = v159 & int32(252)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 1))) = uint8(v161)
					return int32(1)
				}
			}
		}
	} else {
		return int32(1)
	}
}
func F_wolfSSL_EVP_CIPHER_flags(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	v2 = int32(0)
	if l0 == v2 {
		v107 = v2
	} else {
		if l0 == int32(0) {
			v98 = int32(0)
		} else {
			v9 = F_strcmp(m, l0, int32(15927349))
			mBase = m.M
			if v9 == int32(0) {
				v98 = int32(10)
			} else {
				v14 = F_strcmp(m, l0, int32(15927357))
				mBase = m.M
				if v14 == int32(0) {
					v98 = int32(12)
				} else {
					v19 = F_strcmp(m, l0, int32(15919744))
					mBase = m.M
					if v19 == int32(0) {
						v98 = int32(11)
					} else {
						v24 = F_strcmp(m, l0, int32(15919752))
						mBase = m.M
						if v24 == int32(0) {
							v98 = int32(13)
						} else {
							v29 = F_strcmp(m, l0, int32(15927313))
							mBase = m.M
							if v29 == int32(0) {
								v98 = int32(1)
							} else {
								v34 = F_strcmp(m, l0, int32(15927325))
								mBase = m.M
								if v34 == int32(0) {
									v98 = int32(2)
								} else {
									v39 = F_strcmp(m, l0, int32(15927337))
									mBase = m.M
									if v39 == int32(0) {
										v98 = int32(3)
									} else {
										v44 = F_strcmp(m, l0, int32(15919765))
										mBase = m.M
										if v44 == int32(0) {
											v98 = int32(21)
										} else {
											v49 = F_strcmp(m, l0, int32(15919777))
											mBase = m.M
											if v49 == int32(0) {
												v98 = int32(22)
											} else {
												v54 = F_strcmp(m, l0, int32(15919789))
												mBase = m.M
												if v54 == int32(0) {
													v98 = int32(23)
												} else {
													v59 = F_strcmp(m, l0, int32(15919801))
													mBase = m.M
													if v59 == int32(0) {
														v98 = int32(4)
													} else {
														v64 = F_strcmp(m, l0, int32(15919813))
														mBase = m.M
														if v64 == int32(0) {
															v98 = int32(5)
														} else {
															v69 = F_strcmp(m, l0, int32(15919825))
															mBase = m.M
															if v69 == int32(0) {
																v98 = int32(6)
															} else {
																v74 = F_strcmp(m, l0, int32(15919837))
																mBase = m.M
																if v74 == int32(0) {
																	v98 = int32(7)
																} else {
																	v79 = F_strcmp(m, l0, int32(15919849))
																	mBase = m.M
																	if v79 == int32(0) {
																		v98 = int32(8)
																	} else {
																		v84 = F_strcmp(m, l0, int32(15919861))
																		mBase = m.M
																		if v84 == int32(0) {
																			v98 = int32(9)
																		} else {
																			v89 = F_strcmp(m, l0, int32(15919888))
																			mBase = m.M
																			if v89 == int32(0) {
																				v98 = int32(38)
																			} else {
																				v96 = F_strcmp(m, l0, int32(15919906))
																				mBase = m.M
																				if v96 != 0 {
																					v97 = int32(0)
																				} else {
																					v97 = int32(39)
																				}
																				v98 = v97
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
		v100 = v98 - int32(1)
		if base.Ui32(int32(37)) < base.Ui32(v100) {
			v107 = v2
		} else {
			v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+int32(15928128))), 0, 1))))
			v107 = v105
		}
	}
	return v107
}
func F_wolfSSL_EVP_Cipher(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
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
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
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
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v173 int32
	_ = v173
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v202 int32
	_ = v202
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v220 int32
	_ = v220
	var v233 int32
	_ = v233
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v254 int32
	_ = v254
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v272 int32
	_ = v272
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v333 int32
	_ = v333
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v354 int32
	_ = v354
	var v363, v363__h uint64
	_, _ = v363, v363__h
	var v366 int64
	_ = v366
	var v368 int64
	_ = v368
	var v377 int32
	_ = v377
	if l0 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(-1)
L2:
	;
	goto L3
L3:
	;
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
	v19 = v17 - int32(21)
	if int32(1)<<(uint(v19)%32)&int32(1043857415) != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	return v377
L5:
	;
	v27 = base.B2i32(base.Ui32(v19) <= base.Ui32(int32(29)))
	goto L7
L6:
	;
	v27 = int32(0)
	goto L7
L7:
	;
	if v27 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	if l2 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	v42 = int32(-1)
	switch v17 - int32(1) {
	case 0, 1, 2:
		goto L27
	case 3, 4, 5:
		goto L24
	case 6, 7, 8:
		goto L25
	case 9:
		goto L23
	default:
		v377 = v42
		goto L4
	case 11:
		goto L22
	case 14:
		goto L21
	case 20, 21, 22:
		goto L26
	}
L11:
	;
	if l1 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	if l1 != 0 {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v30 = int32(0)
	if l3 == v30 {
		v377 = v30
		goto L4
	} else {
		goto L14
	}
L14:
	;
	goto L11
L15:
	;
	return int32(-1)
L16:
	;
	goto L17
L17:
	;
	if l2 == int32(0) {
		v377 = int32(-1)
		goto L4
	} else {
		goto L18
	}
L18:
	;
	goto L10
L19:
	;
	if v333 < int32(0) {
		v377 = v42
		goto L4
	} else {
		goto L112
	}
L20:
	;
	v333 = l3
	goto L19
L21:
	;
	if l3 == int32(0) {
		goto L20
	} else {
		goto L111
	}
L22:
	;
	v306 = l0 + int32(32)
	v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v307 != 0 {
		goto L105
	} else {
		goto L106
	}
L23:
	;
	v299 = l0 + int32(32)
	v300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v300 != 0 {
		goto L101
	} else {
		goto L102
	}
L24:
	;
	v296 = F_wc_AesCtrEncrypt(m, l0+int32(32), l1, l2, l3)
	mBase = m.M
	if v296 != 0 {
		goto L97
	} else {
		goto L98
	}
L25:
	;
	v184 = l0 + int32(32)
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v185 != 0 {
		goto L67
	} else {
		goto L68
	}
L26:
	;
	if l1 != 0 {
		goto L35
	} else {
		goto L36
	}
L27:
	;
	v46 = l0 + int32(32)
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v47 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	if v50 != 0 {
		goto L32
	} else {
		goto L33
	}
L29:
	;
	v48 = F_wc_AesCbcEncrypt(m, v46, l1, l2, l3)
	mBase = m.M
	v50 = v48
	goto L28
L30:
	;
	goto L31
L31:
	;
	v49 = F_wc_AesCbcDecrypt(m, v46, l1, l2, l3)
	mBase = m.M
	v50 = v49
	goto L28
L32:
	;
	v53 = v50
	goto L34
L33:
	;
	v53 = l3 & int32(-16)
	goto L34
L34:
	;
	v333 = v53
	goto L19
L35:
	;
	v77 = int32(0)
	if l1 == v77 {
		v150 = v77
		goto L47
	} else {
		goto L48
	}
L36:
	;
	if l2 == int32(0) {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	if l3 <= int32(0) {
		goto L20
	} else {
		goto L38
	}
L38:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 4)))
	if base.Ui32(v58^int32(2147483647)) < base.Ui32(l3) {
		v377 = v42
		goto L4
	} else {
		goto L39
	}
L39:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
	v64 = F_wolfSSL_Realloc(m, v62, v58+l3)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	return int32(0)
L41:
	;
	if v64 == int32(0) {
		v377 = v42
		goto L4
	} else {
		goto L42
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4))) = v64
	if l3 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 4)))
	base.MemoryCopy(m, v64+v71, l2, l3)
	goto L45
L44:
	;
	goto L45
L45:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 4))) = v74 + l3
	goto L20
L46:
	;
	if v173 == int32(0) {
		goto L20
	} else {
		goto L65
	}
L47:
	;
	if l2 != 0 {
		v173 = v150
		goto L46
	} else {
		goto L61
	}
L48:
	;
	if l2 == int32(0) {
		v150 = v77
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v83 = l0 + int32(500)
	v85 = l0 + int32(14)
	v87 = l0 + int32(32)
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 476, 4)))
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v92 != 0 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 1))))
	if v96&int32(2) == int32(0) {
		v173 = v95
		goto L46
	} else {
		goto L54
	}
L51:
	;
	v93 = F_wc_AesGcmEncrypt(m, v87, l1, l2, l3, v85, v91, v83, v90, v89, v88)
	mBase = m.M
	v95 = v93
	goto L50
L52:
	;
	goto L53
L53:
	;
	v94 = F_wc_AesGcmDecrypt(m, v87, l1, l2, l3, v85, v91, v83, v90, v89, v88)
	mBase = m.M
	v95 = v94
	goto L50
L54:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
	if v101 <= int32(0) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 1))))
	v144 = v142 & int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 1))) = uint8(v144)
	v150 = v95
	goto L47
L56:
	;
	v107 = v101
	goto L57
L57:
	;
	v118 = v107 + (l0 + int32(279))
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))))
	v121 = v119 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))) = uint8(v121)
	if v121&int32(255) == v121 {
		goto L55
	} else {
		goto L59
	}
L58:
	;
	goto L55
L59:
	;
	v126 = int32(1)
	if v126 < v107 {
		v107 = v107 - v126
		goto L57
	} else {
		goto L60
	}
L60:
	;
	goto L58
L61:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
	if v158 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 4))) = int32(0)
	v173 = v150
	goto L46
L63:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 4)))
	if v161 == int32(0) {
		goto L62
	} else {
		goto L64
	}
L64:
	;
	base.MemoryFill(m, v158, int32(0), v161)
	goto L62
L65:
	;
	v333 = v173
	goto L19
L66:
	;
	if v290 != 0 {
		goto L94
	} else {
		goto L95
	}
L67:
	;
	v188 = m.G0
	v190 = v188 - int32(16)
	m.G0 = v190
	v192 = int32(-173)
	if v184 == int32(0) {
		v233 = v192
		goto L71
	} else {
		goto L72
	}
L68:
	;
	goto L69
L69:
	;
	v240 = m.G0
	v242 = v240 - int32(16)
	m.G0 = v242
	v244 = int32(-173)
	if v184 == int32(0) {
		v285 = v244
		goto L83
	} else {
		goto L84
	}
L70:
	;
	v290 = v233
	goto L66
L71:
	;
	m.G0 = v190 + int32(16)
	goto L70
L72:
	;
	if l1 == int32(0) {
		v233 = v192
		goto L71
	} else {
		goto L73
	}
L73:
	;
	if l2 == int32(0) {
		v233 = v192
		goto L71
	} else {
		goto L74
	}
L74:
	;
	if l3&int32(15) != 0 {
		v233 = int32(-279)
		goto L71
	} else {
		goto L75
	}
L75:
	;
	v202 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 12, 4))) = v202
	if l3 != 0 {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v209 = v202
	goto L79
L77:
	;
	goto L78
L78:
	;
	v233 = int32(0)
	goto L71
L79:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 240, 4)))
	F_AesEncrypt_C(m, v184, l2+v209, l1+v209, int32(base.Ui32(v213)>>(uint(int32(1))%32)), v190+int32(12))
	mBase = m.M
	v220 = v209 + int32(16)
	if base.Ui32(v220) < base.Ui32(l3) {
		v209 = v220
		goto L79
	} else {
		goto L81
	}
L80:
	;
	goto L78
L81:
	;
	goto L80
L82:
	;
	v290 = v285
	goto L66
L83:
	;
	m.G0 = v242 + int32(16)
	goto L82
L84:
	;
	if l1 == int32(0) {
		v285 = v244
		goto L83
	} else {
		goto L85
	}
L85:
	;
	if l2 == int32(0) {
		v285 = v244
		goto L83
	} else {
		goto L86
	}
L86:
	;
	if l3&int32(15) != 0 {
		v285 = int32(-279)
		goto L83
	} else {
		goto L87
	}
L87:
	;
	v254 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 12, 4))) = v254
	if l3 != 0 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v261 = v254
	goto L91
L89:
	;
	goto L90
L90:
	;
	v285 = int32(0)
	goto L83
L91:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 240, 4)))
	F_AesDecrypt_C(m, v184, l2+v261, l1+v261, int32(base.Ui32(v265)>>(uint(int32(1))%32)), v242+int32(12))
	mBase = m.M
	v272 = v261 + int32(16)
	if base.Ui32(v272) < base.Ui32(l3) {
		v261 = v272
		goto L91
	} else {
		goto L93
	}
L92:
	;
	goto L90
L93:
	;
	goto L92
L94:
	;
	v293 = v290
	goto L96
L95:
	;
	v293 = l3 & int32(-16)
	goto L96
L96:
	;
	v333 = v293
	goto L19
L97:
	;
	v297 = v296
	goto L99
L98:
	;
	v297 = l3
	goto L99
L99:
	;
	v333 = v297
	goto L19
L100:
	;
	v333 = l3 & int32(-8)
	goto L19
L101:
	;
	v301 = F_wc_Des_CbcEncrypt(m, v299, l1, l2, l3)
	mBase = m.M
	goto L100
L102:
	;
	goto L103
L103:
	;
	v302 = F_wc_Des_CbcDecrypt(m, v299, l1, l2, l3)
	mBase = m.M
	goto L100
L104:
	;
	if v310 != 0 {
		goto L108
	} else {
		goto L109
	}
L105:
	;
	v308 = F_wc_Des3_CbcEncrypt(m, v306, l1, l2, l3)
	mBase = m.M
	v310 = v308
	goto L104
L106:
	;
	goto L107
L107:
	;
	v309 = F_wc_Des3_CbcDecrypt(m, v306, l1, l2, l3)
	mBase = m.M
	v310 = v309
	goto L104
L108:
	;
	v313 = v310
	goto L110
L109:
	;
	v313 = l3 & int32(-8)
	goto L110
L110:
	;
	v333 = v313
	goto L19
L111:
	;
	base.MemoryCopy(m, l1, l2, l3)
	goto L20
L112:
	;
	v343 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
	switch v343 - int32(1) {
	case 0, 1, 2:
		goto L118
	case 3, 4, 5:
		goto L116
	case 6, 7, 8, 13, 14, 37, 38:
		goto L113
	case 9:
		goto L115
	default:
		v377 = v42
		goto L4
	case 11:
		goto L114
	case 20, 21, 22:
		goto L117
	}
L113:
	;
	v377 = v333
	goto L4
L114:
	;
	v368 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 8))) = v368
	goto L113
L115:
	;
	v366 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 8))) = v366
	goto L113
L116:
	;
	base.Simd_p_fx31(m, l0)
	goto L113
L117:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 476, 4)))
	if v354 == int32(0) {
		goto L113
	} else {
		goto L120
	}
L118:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 476, 4)))
	if v346 == int32(0) {
		goto L113
	} else {
		goto L119
	}
L119:
	;
	base.MemoryCopy(m, l0+int32(14), l0+int32(280), v346)
	goto L113
L120:
	;
	base.MemoryCopy(m, l0+int32(14), l0+int32(280), v354)
	goto L113
}
func F_wolfSSL_EVP_DecodeBlock(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v10
	if l0 == int32(0) {
		v24 = v10
	} else {
		if l1 == int32(0) {
			v24 = v10
		} else {
			v19 = F_Base64_Decode(m, l1, l2, l0, v8+int32(12))
			mBase = m.M
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
			if v19 != 0 {
				v22 = int32(-1)
			} else {
				v22 = v21
			}
			v24 = v22
		}
	}
	m.G0 = v8 + int32(16)
	return v24
}
func F_wolfSSL_EVP_EncryptInit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v6 = F_wolfSSL_EVP_CipherInit(m, l0, l1, l2, l3, int32(1))
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F_wolfSSL_EVP_MD_CTX_copy(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F_wolfSSL_EVP_MD_CTX_copy_ex(m, l0, l1)
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		return v3
	}
}
func F_wolfSSL_EVP_PKEY_CTX_set1_hkdf_key(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	v4 = int32(0)
	if l0 == v4 {
		v36 = v4
		return v36
	} else {
		if l2 <= int32(0) {
			v36 = v4
			return v36
		} else {
			if l1 == int32(0) {
				v36 = v4
				return v36
			} else {
				v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if v12 == int32(0) {
					v36 = v4
					return v36
				} else {
					v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
					if v15 != int32(1036) {
						v36 = v4
						return v36
					} else {
						v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 4)))
						if v18 != 0 {
							F_wolfSSL_Free(m, v18)
							mBase = m.M
							v22 = m.ExcPending
							if v22 != 0 {
								return int32(0)
							} else {
								v23 = F_wolfSSL_Malloc(m, l2)
								mBase = m.M
								v24 = m.ExcPending
								if v24 != 0 {
									return int32(0)
								} else {
									v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 64, 4))) = v23
									v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 64, 4)))
									if v28 == int32(0) {
										v36 = v4
									} else {
										if l2 != 0 {
											base.MemoryCopy(m, v28, l1, l2)
										} else {
										}
										v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 68, 4))) = l2
										v36 = int32(1)
									}
									return v36
								}
							}
						} else {
							v23 = F_wolfSSL_Malloc(m, l2)
							mBase = m.M
							v24 = m.ExcPending
							if v24 != 0 {
								return int32(0)
							} else {
								v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 64, 4))) = v23
								v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 64, 4)))
								if v28 == int32(0) {
									v36 = v4
								} else {
									if l2 != 0 {
										base.MemoryCopy(m, v28, l1, l2)
									} else {
									}
									v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 68, 4))) = l2
									v36 = int32(1)
								}
								return v36
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_EVP_PKEY_CTX_set_rsa_padding(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	if l0 == int32(0) {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = l1
		return int32(1)
	}
}
func F_wolfSSL_EVP_PKEY_CTX_set_signature_md(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	if l0 == int32(0) {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = l1
		return int32(1)
	}
}
func F_wolfSSL_EVP_PKEY_get0_RSA(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		return v6
	}
}
func F_wolfSSL_EVP_PKEY_sign_init(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	v4 = int32(-2)
	if l0 == int32(0) {
		v16 = v4
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v7 == int32(0) {
			v16 = v4
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
			switch v10 - int32(16) {
			case 0, 2:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(8)
				v16 = int32(1)
			default:
				v16 = v4
			}
		}
	}
	return v16
}
func F_wolfSSL_EVP_PKEY_up_ref(m *base.Module, l0 int32) int32 {
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	if l0 == int32(0) {
		return int32(0)
	} else {
		v8 = int32(1)
		v10 = base.AtomicRmwAdd32(m, l0+int32(16), int32(0), v8)
		return v8
	}
}
func F_wolfSSL_EVP_aes_128_cbc(m *base.Module) int32 {
	return int32(15927313)
}
func F_wolfSSL_EVP_sha512_2(m *base.Module) int32 {
	var v2 int32
	_ = v2
	v2 = F_wolfSSL_EVP_get_digestbyname(m, int32(8813249))
	return v2
}
