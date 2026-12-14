package com.ums.mdm
import kotlinx.coroutines.*
class MdmAgentService(private val adapter: OsManagementAdapter, private val scope: CoroutineScope = CoroutineScope(Dispatchers.IO)) {
  fun initInOrder() { }
  fun onWakeup(signal: String) { scope.launch { pollAndExecute() } }
  suspend fun pollAndExecute() {
    val result = adapter.applyPolicy("{kiosk}", "v2.4")
    if (!result.ok) enterDegradedMode(result.errorCode) else { }
  }
  fun enterDegradedMode(reason: String) { }
  fun recoverFromCorruption() { scope.launch { pollAndExecute() } }
}
