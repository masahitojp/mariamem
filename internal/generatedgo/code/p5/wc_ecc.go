package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_ecc_del_point(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	if l0 == int32(0) {
		return
	} else {
		if l0 != 0 {
			v5 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
			if v5 == int32(0) {
			} else {
				v9 = v5 << (uint(int32(2)) % 32)
				if v9 == int32(0) {
				} else {
					base.MemoryFill(m, l0+int32(8), int32(0), v9)
				}
			}
			v17 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v17)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v17
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v17)
		} else {
		}
		v25 = l0 + int32(2060)
		if v25 != 0 {
			v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 2))))
			if v27 == int32(0) {
			} else {
				v31 = v27 << (uint(int32(2)) % 32)
				if v31 == int32(0) {
				} else {
					base.MemoryFill(m, l0+int32(2068), int32(0), v31)
				}
			}
			v39 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 2))) = uint16(v39)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4))) = v39
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 1))) = uint8(v39)
		} else {
		}
		v47 = l0 + int32(4120)
		if v47 != 0 {
			v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 2))))
			if v49 == int32(0) {
			} else {
				v53 = v49 << (uint(int32(2)) % 32)
				if v53 == int32(0) {
				} else {
					base.MemoryFill(m, l0+int32(4128), int32(0), v53)
				}
			}
			v61 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 2))) = uint16(v61)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4))) = v61
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 1))) = uint8(v61)
		} else {
		}
		v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6180, 1))))
		if v68&int32(1) == int32(0) {
			return
		} else {
			F_wolfSSL_Free(m, l0)
			mBase = m.M
			v74 = m.ExcPending
			if v74 != 0 {
				return
			} else {
				return
			}
		}
	}
}
func F_wc_ecc_export_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v192 int32
	_ = v192
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v15 = int32(-170)
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if base.Ui32(v16-int32(5)) < base.Ui32(int32(-6)) {
			v192 = v15
			return v192
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			if v21 == int32(0) {
				v192 = v15
				return v192
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
				if l5 != 0 {
					if l6 == int32(0) {
						return int32(-173)
					} else {
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						if v29&int32(-2) != int32(2) {
							return int32(-173)
						} else {
							v37 = l0 + int32(6208)
							v40 = m.G0
							v42 = v40 - int32(16)
							m.G0 = v42
							v44 = int32(-173)
							if v37 == int32(0) {
								v77 = v44
							} else {
								if l5 == int32(0) {
									v77 = v44
								} else {
									if l6 == int32(0) {
										v77 = v44
									} else {
										if l7 == int32(1) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4))) = int32(0)
											v58 = F_sp_radix_size(m, v37, int32(16), v42+int32(12))
											mBase = m.M
											if v58 != 0 {
												v77 = v58
											} else {
												v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
												v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v60
												if base.Ui32(v59) < base.Ui32(v60) {
													v77 = int32(-132)
												} else {
													v64 = F_sp_tohex(m, v37, l5)
													mBase = m.M
													v77 = v64
												}
											}
										} else {
											v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v24
											if base.Ui32(v65) < base.Ui32(v24) {
												v77 = int32(-132)
											} else {
												if v24 != 0 {
													base.MemoryFill(m, l5, int32(0), v24)
												} else {
												}
												v71 = F_sp_unsigned_bin_size(m, v37)
												mBase = m.M
												v74 = F_sp_to_unsigned_bin(m, v37, l5+(v24-v71))
												mBase = m.M
												v77 = v74
											}
										}
									}
								}
							}
							m.G0 = v42 + int32(16)
							if v77 != 0 {
								v192 = v77
								return v192
							} else {
								if l1 != 0 {
									if l2 == int32(0) {
										return int32(-173)
									} else {
										v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										if v86 == int32(3) {
											return int32(-173)
										} else {
											v92 = l0 + int32(24)
											v95 = m.G0
											v97 = v95 - int32(16)
											m.G0 = v97
											v99 = int32(-173)
											if v92 == int32(0) {
												v132 = v99
											} else {
												if l1 == int32(0) {
													v132 = v99
												} else {
													if l2 == int32(0) {
														v132 = v99
													} else {
														if l7 == int32(1) {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 12, 4))) = int32(0)
															v113 = F_sp_radix_size(m, v92, int32(16), v97+int32(12))
															mBase = m.M
															if v113 != 0 {
																v132 = v113
															} else {
																v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 12, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v115
																if base.Ui32(v114) < base.Ui32(v115) {
																	v132 = int32(-132)
																} else {
																	v119 = F_sp_tohex(m, v92, l1)
																	mBase = m.M
																	v132 = v119
																}
															}
														} else {
															v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v24
															if base.Ui32(v120) < base.Ui32(v24) {
																v132 = int32(-132)
															} else {
																if v24 != 0 {
																	base.MemoryFill(m, l1, int32(0), v24)
																} else {
																}
																v126 = F_sp_unsigned_bin_size(m, v92)
																mBase = m.M
																v129 = F_sp_to_unsigned_bin(m, v92, l1+(v24-v126))
																mBase = m.M
																v132 = v129
															}
														}
													}
												}
											}
											m.G0 = v97 + int32(16)
											if v132 != 0 {
												v192 = v132
												return v192
											} else {
												if l3 != 0 {
													if l4 == int32(0) {
														return int32(-173)
													} else {
														v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														if v142 == int32(3) {
															v192 = int32(-173)
														} else {
															v146 = l0 + int32(2084)
															v149 = m.G0
															v151 = v149 - int32(16)
															m.G0 = v151
															v153 = int32(-173)
															if v146 == int32(0) {
																v186 = v153
															} else {
																if l3 == int32(0) {
																	v186 = v153
																} else {
																	if l4 == int32(0) {
																		v186 = v153
																	} else {
																		if l7 == int32(1) {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 12, 4))) = int32(0)
																			v167 = F_sp_radix_size(m, v146, int32(16), v151+int32(12))
																			mBase = m.M
																			if v167 != 0 {
																				v186 = v167
																			} else {
																				v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
																				v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 12, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v169
																				if base.Ui32(v168) < base.Ui32(v169) {
																					v186 = int32(-132)
																				} else {
																					v173 = F_sp_tohex(m, v146, l3)
																					mBase = m.M
																					v186 = v173
																				}
																			}
																		} else {
																			v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v24
																			if base.Ui32(v174) < base.Ui32(v24) {
																				v186 = int32(-132)
																			} else {
																				if v24 != 0 {
																					base.MemoryFill(m, l3, int32(0), v24)
																				} else {
																				}
																				v180 = F_sp_unsigned_bin_size(m, v146)
																				mBase = m.M
																				v183 = F_sp_to_unsigned_bin(m, v146, l3+(v24-v180))
																				mBase = m.M
																				v186 = v183
																			}
																		}
																	}
																}
															}
															m.G0 = v151 + int32(16)
															if v186 != 0 {
																v192 = v186
															} else {
																v192 = int32(0)
															}
														}
														return v192
													}
												} else {
													v192 = int32(0)
													return v192
												}
											}
										}
									}
								} else {
									if l3 != 0 {
										if l4 == int32(0) {
											return int32(-173)
										} else {
											v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											if v142 == int32(3) {
												v192 = int32(-173)
											} else {
												v146 = l0 + int32(2084)
												v149 = m.G0
												v151 = v149 - int32(16)
												m.G0 = v151
												v153 = int32(-173)
												if v146 == int32(0) {
													v186 = v153
												} else {
													if l3 == int32(0) {
														v186 = v153
													} else {
														if l4 == int32(0) {
															v186 = v153
														} else {
															if l7 == int32(1) {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 12, 4))) = int32(0)
																v167 = F_sp_radix_size(m, v146, int32(16), v151+int32(12))
																mBase = m.M
																if v167 != 0 {
																	v186 = v167
																} else {
																	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
																	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 12, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v169
																	if base.Ui32(v168) < base.Ui32(v169) {
																		v186 = int32(-132)
																	} else {
																		v173 = F_sp_tohex(m, v146, l3)
																		mBase = m.M
																		v186 = v173
																	}
																}
															} else {
																v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v24
																if base.Ui32(v174) < base.Ui32(v24) {
																	v186 = int32(-132)
																} else {
																	if v24 != 0 {
																		base.MemoryFill(m, l3, int32(0), v24)
																	} else {
																	}
																	v180 = F_sp_unsigned_bin_size(m, v146)
																	mBase = m.M
																	v183 = F_sp_to_unsigned_bin(m, v146, l3+(v24-v180))
																	mBase = m.M
																	v186 = v183
																}
															}
														}
													}
												}
												m.G0 = v151 + int32(16)
												if v186 != 0 {
													v192 = v186
												} else {
													v192 = int32(0)
												}
											}
											return v192
										}
									} else {
										v192 = int32(0)
										return v192
									}
								}
							}
						}
					}
				} else {
					if l1 != 0 {
						if l2 == int32(0) {
							return int32(-173)
						} else {
							v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							if v86 == int32(3) {
								return int32(-173)
							} else {
								v92 = l0 + int32(24)
								v95 = m.G0
								v97 = v95 - int32(16)
								m.G0 = v97
								v99 = int32(-173)
								if v92 == int32(0) {
									v132 = v99
								} else {
									if l1 == int32(0) {
										v132 = v99
									} else {
										if l2 == int32(0) {
											v132 = v99
										} else {
											if l7 == int32(1) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 12, 4))) = int32(0)
												v113 = F_sp_radix_size(m, v92, int32(16), v97+int32(12))
												mBase = m.M
												if v113 != 0 {
													v132 = v113
												} else {
													v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
													v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 12, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v115
													if base.Ui32(v114) < base.Ui32(v115) {
														v132 = int32(-132)
													} else {
														v119 = F_sp_tohex(m, v92, l1)
														mBase = m.M
														v132 = v119
													}
												}
											} else {
												v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v24
												if base.Ui32(v120) < base.Ui32(v24) {
													v132 = int32(-132)
												} else {
													if v24 != 0 {
														base.MemoryFill(m, l1, int32(0), v24)
													} else {
													}
													v126 = F_sp_unsigned_bin_size(m, v92)
													mBase = m.M
													v129 = F_sp_to_unsigned_bin(m, v92, l1+(v24-v126))
													mBase = m.M
													v132 = v129
												}
											}
										}
									}
								}
								m.G0 = v97 + int32(16)
								if v132 != 0 {
									v192 = v132
									return v192
								} else {
									if l3 != 0 {
										if l4 == int32(0) {
											return int32(-173)
										} else {
											v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											if v142 == int32(3) {
												v192 = int32(-173)
											} else {
												v146 = l0 + int32(2084)
												v149 = m.G0
												v151 = v149 - int32(16)
												m.G0 = v151
												v153 = int32(-173)
												if v146 == int32(0) {
													v186 = v153
												} else {
													if l3 == int32(0) {
														v186 = v153
													} else {
														if l4 == int32(0) {
															v186 = v153
														} else {
															if l7 == int32(1) {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 12, 4))) = int32(0)
																v167 = F_sp_radix_size(m, v146, int32(16), v151+int32(12))
																mBase = m.M
																if v167 != 0 {
																	v186 = v167
																} else {
																	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
																	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 12, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v169
																	if base.Ui32(v168) < base.Ui32(v169) {
																		v186 = int32(-132)
																	} else {
																		v173 = F_sp_tohex(m, v146, l3)
																		mBase = m.M
																		v186 = v173
																	}
																}
															} else {
																v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v24
																if base.Ui32(v174) < base.Ui32(v24) {
																	v186 = int32(-132)
																} else {
																	if v24 != 0 {
																		base.MemoryFill(m, l3, int32(0), v24)
																	} else {
																	}
																	v180 = F_sp_unsigned_bin_size(m, v146)
																	mBase = m.M
																	v183 = F_sp_to_unsigned_bin(m, v146, l3+(v24-v180))
																	mBase = m.M
																	v186 = v183
																}
															}
														}
													}
												}
												m.G0 = v151 + int32(16)
												if v186 != 0 {
													v192 = v186
												} else {
													v192 = int32(0)
												}
											}
											return v192
										}
									} else {
										v192 = int32(0)
										return v192
									}
								}
							}
						}
					} else {
						if l3 != 0 {
							if l4 == int32(0) {
								return int32(-173)
							} else {
								v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								if v142 == int32(3) {
									v192 = int32(-173)
								} else {
									v146 = l0 + int32(2084)
									v149 = m.G0
									v151 = v149 - int32(16)
									m.G0 = v151
									v153 = int32(-173)
									if v146 == int32(0) {
										v186 = v153
									} else {
										if l3 == int32(0) {
											v186 = v153
										} else {
											if l4 == int32(0) {
												v186 = v153
											} else {
												if l7 == int32(1) {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 12, 4))) = int32(0)
													v167 = F_sp_radix_size(m, v146, int32(16), v151+int32(12))
													mBase = m.M
													if v167 != 0 {
														v186 = v167
													} else {
														v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
														v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 12, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v169
														if base.Ui32(v168) < base.Ui32(v169) {
															v186 = int32(-132)
														} else {
															v173 = F_sp_tohex(m, v146, l3)
															mBase = m.M
															v186 = v173
														}
													}
												} else {
													v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v24
													if base.Ui32(v174) < base.Ui32(v24) {
														v186 = int32(-132)
													} else {
														if v24 != 0 {
															base.MemoryFill(m, l3, int32(0), v24)
														} else {
														}
														v180 = F_sp_unsigned_bin_size(m, v146)
														mBase = m.M
														v183 = F_sp_to_unsigned_bin(m, v146, l3+(v24-v180))
														mBase = m.M
														v186 = v183
													}
												}
											}
										}
									}
									m.G0 = v151 + int32(16)
									if v186 != 0 {
										v192 = v186
									} else {
										v192 = int32(0)
									}
								}
								return v192
							}
						} else {
							v192 = int32(0)
							return v192
						}
					}
				}
			}
		}
	}
}
func F_wc_ecc_get_oid(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	if l0 <= int32(2131000839) {
		if l0 == int32(0) {
			return int32(-173)
		} else {
			if l0 != int32(1229554967) {
				if l0 != int32(1246332183) {
					return int32(-174)
				} else {
					v26 = int32(18535316)
					if l2 != 0 {
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 40, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v27
					} else {
					}
					if l1 != 0 {
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 36, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v29
					} else {
					}
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
					return v31
				}
			} else {
				v26 = int32(18535368)
				if l2 != 0 {
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 40, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v27
				} else {
				}
				if l1 != 0 {
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 36, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v29
				} else {
				}
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
				return v31
			}
		}
	} else {
		switch l0 - int32(2131000840) {
		case 0:
			v26 = int32(18535472)
			if l2 != 0 {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 40, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v27
			} else {
			}
			if l1 != 0 {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 36, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v29
			} else {
			}
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
			return v31
		case 1:
			v26 = int32(18535420)
			if l2 != 0 {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 40, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v27
			} else {
			}
			if l1 != 0 {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 36, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v29
			} else {
			}
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
			return v31
		case 2:
			v26 = int32(18535264)
			if l2 != 0 {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 40, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v27
			} else {
			}
			if l1 != 0 {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 36, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v29
			} else {
			}
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
			return v31
		default:
			return int32(-174)
		}
	}
}
func F_wc_ecc_import_private_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	v6 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = int32(-173)
	if l0 == v6 {
		v113 = v13
	} else {
		if l4 == int32(0) {
			v113 = v13
		} else {
			if l2 != 0 {
				v18 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v18
				v21 = F_wc_ecc_import_x963_ex2(m, l2, l3, l4, v6, int32(1))
				mBase = m.M
				if v21 < v18 {
					v26 = F_wc_EccPublicKeyDecode(m, l2, v11+int32(12), l4, l3)
					mBase = m.M
					v27 = v26
				} else {
					v27 = v21
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(2)
				v107 = v27
			} else {
				v30 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v30
				if v30 < l1 {
				} else {
				}
				if int32(66) < l1 {
					v102 = int32(-170)
				} else {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
					if v39 != int32(-1) {
						v42 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = v42
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v42
						if l1 < int32(29) {
							v92 = int32(18535264)
							v93 = v42
						} else {
							if base.Ui32(l1) < base.Ui32(int32(31)) {
								v92 = int32(18535316)
								v93 = int32(1)
							} else {
								if base.Ui32(l1) < base.Ui32(int32(33)) {
									v92 = int32(18535368)
									v93 = int32(2)
								} else {
									v86 = base.B2i32(base.Ui32(int32(48)) < base.Ui32(l1))
									if base.Ui32(int32(48)) < base.Ui32(l1) {
										v87 = int32(18535472)
									} else {
										v87 = int32(18535420)
									}
									if base.Ui32(int32(48)) < base.Ui32(l1) {
										v90 = int32(4)
									} else {
										v90 = int32(3)
									}
									v92 = v87
									v93 = v90
								}
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = v92
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v93
					} else {
					}
					v102 = int32(0)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(3)
				v107 = v102
			}
			if v107 != 0 {
				v113 = v107
			} else {
				v110 = F_sp_read_unsigned_bin(m, l4+int32(6208), l0, l1)
				mBase = m.M
				v113 = v110
			}
		}
	}
	m.G0 = v11 + int32(16)
	return v113
}
func F_wc_ecc_set_curve(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v80 int32
	_ = v80
	v5 = int32(-173)
	if l0 == int32(0) {
		v80 = v5
		return v80
	} else {
		v8 = int32(0)
		if base.B2i32(l2 < v8)&base.B2i32(l1 <= v8) != 0 {
			v80 = v5
			return v80
		} else {
			if int32(66) < l1 {
				return int32(-170)
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if v17 != int32(-1) {
					v20 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v20
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v20
					if v20 < l2 {
						v27 = int32(-172)
						v29 = l2 - int32(4)
						if base.Ui32(int32(12)) < base.Ui32(v29) {
							v80 = v27
						} else {
							if int32(base.Ui32(int32(7177))>>(uint(v29)%32))&int32(1) == int32(0) {
								v80 = v27
							} else {
								v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29<<(uint(int32(2))%32)+int32(18535576))), 0, 4)))
								v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(15954432))), 0, 1))))
								v70 = v42
								v71 = v45
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v70
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v71
								v80 = int32(0)
							}
						}
					} else {
						if l1 < int32(29) {
							v70 = int32(18535264)
							v71 = v20
						} else {
							if base.Ui32(l1) < base.Ui32(int32(31)) {
								v70 = int32(18535316)
								v71 = int32(1)
							} else {
								if base.Ui32(l1) < base.Ui32(int32(33)) {
									v70 = int32(18535368)
									v71 = int32(2)
								} else {
									v64 = base.B2i32(base.Ui32(int32(48)) < base.Ui32(l1))
									if base.Ui32(int32(48)) < base.Ui32(l1) {
										v65 = int32(18535472)
									} else {
										v65 = int32(18535420)
									}
									if base.Ui32(int32(48)) < base.Ui32(l1) {
										v68 = int32(4)
									} else {
										v68 = int32(3)
									}
									v70 = v65
									v71 = v68
								}
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v70
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v71
						v80 = int32(0)
					}
				} else {
					v80 = int32(0)
				}
				return v80
			}
		}
	}
}
func F_wc_ecc_sig_size(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4, v4__h uint64
	_, _ = v4, v4__h
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v20 int32
	_ = v20
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	v2 = int32(0)
	v4, v4__h = 0x0, 0x0
	v5 = m.G0
	v7 = v5 - int32(208)
	m.G0 = v7
	if l0 == v2 {
		v184 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v7 + int32(208)
	return v184
L2:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v11 == int32(0) {
		v184 = v2
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 8))) = int64(0)
	v17, v17__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v7, int32(16), v17, v17__h)
	v20 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 4))) = v20
	base.Simd_p_v128_store(m, v7, v20, v4, v4__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4))) = v7 + int32(48)
	v30 = F_wc_ecc_curve_load(m, v11, v7, int32(8))
	mBase = m.M
	if v30 == v20 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
	if v33 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	v163 = v30
	goto L6
L6:
	;
	v166 = int32(3)
	if v14<<(uint(v166)%32) < v163 {
		goto L65
	} else {
		goto L66
	}
L7:
	;
	if v7 != 0 {
		goto L29
	} else {
		goto L30
	}
L8:
	;
	v91 = int32(0)
	goto L7
L9:
	;
	goto L10
L10:
	;
	v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 2))))
	if v40 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v91 = int32(0)
	goto L7
L12:
	;
	goto L13
L13:
	;
	v53 = v40<<(uint(int32(2))%32) + v33 + int32(4)
	v55 = v40 << (uint(int32(5)) % 32)
	v56 = v40 + int32(1)
	goto L15
L14:
	;
	if base.Ui32(v57) <= base.Ui32(int32(65535)) {
		goto L19
	} else {
		goto L20
	}
L15:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	if v57 != 0 {
		goto L14
	} else {
		goto L17
	}
L16:
	;
	v91 = int32(0)
	goto L7
L17:
	;
	v63 = v56 - int32(1)
	if int32(2) <= v63 {
		v53 = v53 - int32(4)
		v55 = v55 - int32(32)
		v56 = v63
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	v91 = v55 - base.I32_clz(v57)
	goto L7
L20:
	;
	goto L21
L21:
	;
	if int32(0) <= v57 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v74 = v57
	v75 = v55
	goto L25
L23:
	;
	v85 = v55
	goto L24
L24:
	;
	v91 = v85
	goto L7
L25:
	;
	v77 = int32(1)
	v78 = v75 - v77
	v80 = v74 << (uint(v77) % 32)
	if int32(0) <= v80 {
		v74 = v80
		v75 = v78
		goto L25
	} else {
		goto L27
	}
L26:
	;
	v85 = v78
	goto L24
L27:
	;
	goto L26
L28:
	;
	v163 = v91
	goto L6
L29:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))))
	if v94&int32(1) != 0 {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	goto L31
L31:
	;
	goto L28
L32:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	if v97 != 0 {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	v104 = v94
	goto L34
L34:
	;
	if v104&int32(2) != 0 {
		goto L38
	} else {
		goto L39
	}
L35:
	;
	F_sp_clear(m, v97)
	mBase = m.M
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))))
	v100 = v99
	goto L37
L36:
	;
	v100 = v94
	goto L37
L37:
	;
	v102 = v100 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))) = uint8(v102)
	v104 = v102
	goto L34
L38:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
	if v108 != 0 {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	v115 = v104
	goto L40
L40:
	;
	if v115&int32(4) != 0 {
		goto L44
	} else {
		goto L45
	}
L41:
	;
	F_sp_clear(m, v108)
	mBase = m.M
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))))
	v111 = v110
	goto L43
L42:
	;
	v111 = v104
	goto L43
L43:
	;
	v113 = v111 & int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))) = uint8(v113)
	v115 = v113
	goto L40
L44:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
	if v119 != 0 {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	v126 = v115
	goto L46
L46:
	;
	if v126&int32(8) != 0 {
		goto L50
	} else {
		goto L51
	}
L47:
	;
	F_sp_clear(m, v119)
	mBase = m.M
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))))
	v122 = v121
	goto L49
L48:
	;
	v122 = v115
	goto L49
L49:
	;
	v124 = v122 & int32(251)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))) = uint8(v124)
	v126 = v124
	goto L46
L50:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
	if v130 != 0 {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	v137 = v126
	goto L52
L52:
	;
	if v137&int32(16) != 0 {
		goto L56
	} else {
		goto L57
	}
L53:
	;
	F_sp_clear(m, v130)
	mBase = m.M
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))))
	v133 = v132
	goto L55
L54:
	;
	v133 = v126
	goto L55
L55:
	;
	v135 = v133 & int32(247)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))) = uint8(v135)
	v137 = v135
	goto L52
L56:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
	if v141 != 0 {
		goto L59
	} else {
		goto L60
	}
L57:
	;
	v148 = v137
	goto L58
L58:
	;
	if v148&int32(32) == int32(0) {
		goto L62
	} else {
		goto L63
	}
L59:
	;
	F_sp_clear(m, v141)
	mBase = m.M
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))))
	v144 = v143
	goto L61
L60:
	;
	v144 = v137
	goto L61
L61:
	;
	v146 = v144 & int32(239)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))) = uint8(v146)
	v148 = v146
	goto L58
L62:
	;
	v159 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))) = uint8(v159)
	goto L31
L63:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
	if v154 == int32(0) {
		goto L62
	} else {
		goto L64
	}
L64:
	;
	F_sp_clear(m, v154)
	mBase = m.M
	goto L62
L65:
	;
	v171 = (v163 + int32(7)) >> (uint(v166) % 32)
	goto L67
L66:
	;
	v171 = v14
	goto L67
L67:
	;
	v174 = int32(7)
	if v163&v174 != 0 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v178 = v174
	goto L70
L69:
	;
	v178 = int32(9)
	goto L70
L70:
	;
	v179 = v171<<(uint(int32(1))%32) + v178
	v184 = v179 - base.B2i32(v179 < int32(130))
	goto L1
}
func F_wc_ecc_verify_hash(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v139 int32
	_ = v139
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v168 int32
	_ = v168
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v198 int32
	_ = v198
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v219 int32
	_ = v219
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v245 int32
	_ = v245
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v265 int32
	_ = v265
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	v12 = m.G0
	if l5 != 0 {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4)))
		if v13 == int32(0) {
			v62 = v12 - int32(160)
			m.G0 = v62
			v65 = v62
			v66 = v62
			v68 = int32(37)
		} else {
			v16 = int32(3)
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
			v21 = v17<<(uint(v16)%32) + int32(24)
			v22 = int32(2)
			if base.Ui32(v21) < base.Ui32(int32(32)) {
				v32 = v16
			} else {
				v32 = int32(base.Ui32(int32(base.Ui32(v21)>>(uint(v22)%32))&int32(1073741816)+int32(12)) >> (uint(v22) % 32))
			}
			v39 = v12 - (v32<<(uint(int32(2))%32)+int32(15))&int32(-16)
			m.G0 = v39
			v41 = int32(3)
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
			v46 = v42<<(uint(v41)%32) + int32(24)
			if base.Ui32(v46) < base.Ui32(int32(32)) {
				v65 = v39
				v66 = v39
				v68 = v41
			} else {
				v49 = int32(2)
				v65 = v39
				v66 = v39
				v68 = int32(base.Ui32(int32(base.Ui32(v46)>>(uint(v49)%32))&int32(1073741816)+int32(12)) >> (uint(v49) % 32))
			}
		}
	} else {
		v62 = v12 - int32(160)
		m.G0 = v62
		v65 = v62
		v66 = v62
		v68 = int32(37)
	}
	v75 = v66 - (v68<<(uint(int32(2))%32)+int32(15))&int32(-16)
	m.G0 = v75
	v77 = int32(-170)
	if l0 == int32(0) {
		v279 = v77
		m.G0 = v12
		return v279
	} else {
		if l2 == int32(0) {
			v279 = v77
			m.G0 = v12
			return v279
		} else {
			if l4 == int32(0) {
				v279 = v77
				m.G0 = v12
				return v279
			} else {
				if l5 == int32(0) {
					v279 = v77
					m.G0 = v12
					return v279
				} else {
					if base.Ui32(l3-int32(65)) < base.Ui32(int32(-49)) {
						v279 = int32(-279)
						m.G0 = v12
						return v279
					} else {
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4)))
						if v91 != 0 {
							v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
							v96 = v92<<(uint(int32(3))%32) + int32(24)
							if base.Ui32(v96) <= base.Ui32(int32(31)) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4))) = int32(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 8))) = int64(0)
								v114 = int32(12)
							} else {
								v109 = int32(base.Ui32(v96)>>(uint(int32(2))%32))&int32(1073741816) + int32(12)
								if v109 == int32(0) {
									v114 = v109
								} else {
									base.MemoryFill(m, v65, int32(0), v109)
									v114 = v109
								}
							}
							if v114 != 0 {
								base.MemoryFill(m, v75, int32(0), v114)
							} else {
							}
							v130 = int32(base.Ui32(v96)>>(uint(int32(4))%32)) | int32(1)
						} else {
							v121 = int32(0)
							v122 = int32(148)
							base.MemoryFill(m, v65, v121, v122)
							base.MemoryFill(m, v75, v121, v122)
							v130 = int32(35)
						}
						v132 = int32(-98)
						if v65 == int32(0) {
							v147 = v132
						} else {
							if base.Ui32(int32(512)) < base.Ui32(v130-int32(1)) {
								v147 = v132
							} else {
								v139 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 2))) = uint16(v139)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4))) = v139
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 1))) = uint8(v139)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 2, 2))) = uint16(v130)
								v147 = v139
							}
						}
						if v147 != 0 {
							v279 = v147
							m.G0 = v12
							return v279
						} else {
							v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4)))
							if v148 != 0 {
								v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
								v159 = int32(base.Ui32(v149<<(uint(int32(3))%32)+int32(24))>>(uint(int32(4))%32)) | int32(1)
							} else {
								v159 = int32(35)
							}
							v161 = int32(-98)
							if v75 == int32(0) {
								v176 = v161
							} else {
								if base.Ui32(int32(512)) < base.Ui32(v159-int32(1)) {
									v176 = v161
								} else {
									v168 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 2))) = uint16(v168)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 8, 4))) = v168
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 1))) = uint8(v168)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 2, 2))) = uint16(v159)
									v176 = v168
								}
							}
							if v176 != 0 {
								v279 = v176
								m.G0 = v12
								return v279
							} else {
								v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
								switch v178 {
								case 0, 5:
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = int32(5)
									v181 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v181
									v186 = m.G0
									v188 = v186 - int32(112)
									m.G0 = v188
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 12, 4))) = v181
									base.MemoryFill(m, v188+int32(16), v181, int32(84))
									v198 = int32(9)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 96, 1))) = uint8(v198)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 52, 4))) = v65
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 68, 1))) = uint8(v198)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 80, 4))) = v75
									v208 = int32(0)
									v211 = F_GetASN_Items(m, int32(15940024), v188+int32(16), int32(3), v208, l0, v188+int32(12), l1)
									mBase = m.M
									if v211 == v208 {
										v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 12, 4)))
										if v214 == l1 {
											v219 = v181
										} else {
											F_sp_clear(m, v65)
											mBase = m.M
											F_sp_clear(m, v75)
											mBase = m.M
											v219 = int32(-171)
										}
									} else {
										F_sp_clear(m, v65)
										mBase = m.M
										F_sp_clear(m, v75)
										mBase = m.M
										v219 = int32(-171)
									}
									m.G0 = v188 + int32(112)
									if v219 < int32(0) {
										v276 = v219
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = int32(0)
										v279 = v276
										m.G0 = v12
										return v279
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = int32(6)
										v228 = F_wc_ecc_verify_hash_ex(m, v65, v75, l2, l3, l4, l5)
										mBase = m.M
										v231 = m.ExcPending
										if v231 != 0 {
											return int32(0)
										} else {
											if v65 != 0 {
												v233 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 2))))
												if v233 == int32(0) {
												} else {
													v237 = v233 << (uint(int32(2)) % 32)
													if v237 == int32(0) {
													} else {
														base.MemoryFill(m, v65+int32(8), int32(0), v237)
													}
												}
												v245 = int32(0)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 2))) = uint16(v245)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4))) = v245
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 1))) = uint8(v245)
											} else {
											}
											if v75 != 0 {
												v253 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 2))))
												if v253 == int32(0) {
												} else {
													v257 = v253 << (uint(int32(2)) % 32)
													if v257 == int32(0) {
													} else {
														base.MemoryFill(m, v75+int32(8), int32(0), v257)
													}
												}
												v265 = int32(0)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 2))) = uint16(v265)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 8, 4))) = v265
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 1))) = uint8(v265)
											} else {
											}
											if v228 < int32(0) {
												v276 = v228
											} else {
												v276 = int32(0)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = int32(0)
											v279 = v276
											m.G0 = v12
											return v279
										}
									}
								default:
									v276 = int32(-192)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = int32(0)
									v279 = v276
									m.G0 = v12
									return v279
								case 6:
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = int32(6)
									v228 = F_wc_ecc_verify_hash_ex(m, v65, v75, l2, l3, l4, l5)
									mBase = m.M
									v231 = m.ExcPending
									if v231 != 0 {
										return int32(0)
									} else {
										if v65 != 0 {
											v233 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 2))))
											if v233 == int32(0) {
											} else {
												v237 = v233 << (uint(int32(2)) % 32)
												if v237 == int32(0) {
												} else {
													base.MemoryFill(m, v65+int32(8), int32(0), v237)
												}
											}
											v245 = int32(0)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 2))) = uint16(v245)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4))) = v245
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 1))) = uint8(v245)
										} else {
										}
										if v75 != 0 {
											v253 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 2))))
											if v253 == int32(0) {
											} else {
												v257 = v253 << (uint(int32(2)) % 32)
												if v257 == int32(0) {
												} else {
													base.MemoryFill(m, v75+int32(8), int32(0), v257)
												}
											}
											v265 = int32(0)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 2))) = uint16(v265)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 8, 4))) = v265
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 1))) = uint8(v265)
										} else {
										}
										if v228 < int32(0) {
											v276 = v228
										} else {
											v276 = int32(0)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = int32(0)
										v279 = v276
										m.G0 = v12
										return v279
									}
								case 7:
									v276 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = int32(0)
									v279 = v276
									m.G0 = v12
									return v279
								}
							}
						}
					}
				}
			}
		}
	}
}
