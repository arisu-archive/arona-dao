package battle

type PassiveTriggerEvent int32

const (
	PassiveTriggerEvent_None                                                             PassiveTriggerEvent = 0
	PassiveTriggerEvent_Immediate                                                        PassiveTriggerEvent = 1
	PassiveTriggerEvent_BattleEntity_NormalAttack                                        PassiveTriggerEvent = 2
	PassiveTriggerEvent_BattleEntity_UseSkillStart                                       PassiveTriggerEvent = 3
	PassiveTriggerEvent_BattleEntity_Attack                                              PassiveTriggerEvent = 4
	PassiveTriggerEvent_BattleEntity_Damaged                                             PassiveTriggerEvent = 5
	PassiveTriggerEvent_BattleEntity_Polling                                             PassiveTriggerEvent = 6
	PassiveTriggerEvent_BattleEntity_Heal                                                PassiveTriggerEvent = 7
	PassiveTriggerEvent_BattleEntity_Healed                                              PassiveTriggerEvent = 8
	PassiveTriggerEvent_BattleEntity_Dying                                               PassiveTriggerEvent = 9
	PassiveTriggerEvent_BattleEntity_Attacked                                            PassiveTriggerEvent = 11
	PassiveTriggerEvent_BattleEntity_Dodged                                              PassiveTriggerEvent = 12
	PassiveTriggerEvent_BattleEntity_AttackCritical                                      PassiveTriggerEvent = 13
	PassiveTriggerEvent_BattleEntity_Died                                                PassiveTriggerEvent = 14
	PassiveTriggerEvent_BattleEntity_KillEnemy                                           PassiveTriggerEvent = 15
	PassiveTriggerEvent_BattleEntity_Reload                                              PassiveTriggerEvent = 16
	PassiveTriggerEvent_BattleEntity_UseSkillEnd                                         PassiveTriggerEvent = 17
	PassiveTriggerEvent_BattleEntity_AddLogicEffectTemplate                              PassiveTriggerEvent = 18
	PassiveTriggerEvent_BattleEntity_CoverStart                                          PassiveTriggerEvent = 19
	PassiveTriggerEvent_BattleEntity_CoverEnd                                            PassiveTriggerEvent = 20
	PassiveTriggerEvent_BattleEntity_DamageHit                                           PassiveTriggerEvent = 21
	PassiveTriggerEvent_BattleEntity_RemoveLogicEffectTemplate                           PassiveTriggerEvent = 22
	PassiveTriggerEvent_BattleEntity_AddLogicEffectCategory                              PassiveTriggerEvent = 23
	PassiveTriggerEvent_BattleEntity_AddLogicEffectGroupId                               PassiveTriggerEvent = 24
	PassiveTriggerEvent_BattleEntity_RemoveLogicEffectGroupId                            PassiveTriggerEvent = 25
	PassiveTriggerEvent_BattleEntity_KillAlly                                            PassiveTriggerEvent = 26
	PassiveTriggerEvent_BattleEntity_CountLogicEffectCategory                            PassiveTriggerEvent = 27
	PassiveTriggerEvent_BattleEntity_UseExSkillCost                                      PassiveTriggerEvent = 28
	PassiveTriggerEvent_BattleEntity_AppliedLogicEffectCategory                          PassiveTriggerEvent = 29
	PassiveTriggerEvent_BattleEntity_AppliedLogicEffectGroupId                           PassiveTriggerEvent = 30
	PassiveTriggerEvent_BattleEntity_AppliedLogicEffectTemplate                          PassiveTriggerEvent = 31
	PassiveTriggerEvent_BattleEntity_AppliedLogicEffectData                              PassiveTriggerEvent = 32
	PassiveTriggerEvent_BattleEntity_KillShot_Damaged                                    PassiveTriggerEvent = 33
	PassiveTriggerEvent_BattleEntity_DecreasedAmmoCount                                  PassiveTriggerEvent = 34
	PassiveTriggerEvent_BattleEntity_DispelLogicEffectCategory                           PassiveTriggerEvent = 35
	PassiveTriggerEvent_BattleEntity_DispelledLogicEffectCategory                        PassiveTriggerEvent = 36
	PassiveTriggerEvent_BattleEntity_DispelIncludeLogicEffectGroupId                     PassiveTriggerEvent = 37
	PassiveTriggerEvent_BattleEntity_DispelledIncludeLogicEffectGroupId                  PassiveTriggerEvent = 38
	PassiveTriggerEvent_BattleEntity_DispelExcludeLogicEffectGroupId                     PassiveTriggerEvent = 39
	PassiveTriggerEvent_BattleEntity_DispelledExcludeLogicEffectGroupId                  PassiveTriggerEvent = 40
	PassiveTriggerEvent_BattleEntity_AppliedLogicEffectCategoryExcludeLogicEffectGroupId PassiveTriggerEvent = 41
	PassiveTriggerEvent_Battle_Polling                                                   PassiveTriggerEvent = 101
	PassiveTriggerEvent_Battle_Periodic                                                  PassiveTriggerEvent = 105
	PassiveTriggerEvent_BattleEntityState_OnOff                                          PassiveTriggerEvent = 301
	PassiveTriggerEvent_BattleEntityState_NotMoving                                      PassiveTriggerEvent = 302
	PassiveTriggerEvent_BattleEntityState_Reloading                                      PassiveTriggerEvent = 303
	PassiveTriggerEvent_BattleEntityState_Moving                                         PassiveTriggerEvent = 304
)
