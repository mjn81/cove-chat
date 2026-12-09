package com.cove.chat.ui.navigation

import androidx.compose.runtime.Composable
import android.widget.Toast
import com.cove.chat.data.remote.ApiStandard
import com.cove.chat.ui.components.I18nToast
import kotlinx.coroutines.launch
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import com.cove.chat.ui.screens.WhisperInviteDialog
import com.cove.chat.ui.screens.WhisperScreen
import com.cove.chat.ui.screens.WhisperStartDialog
import com.cove.chat.notify.CallCoordinator
import com.cove.chat.notify.OpenChatRequest
import com.cove.chat.service.BackgroundConnection
import com.cove.chat.ui.screens.IncomingCallDialog
import androidx.compose.animation.core.FastOutSlowInEasing
import androidx.compose.animation.core.tween
import androidx.compose.animation.slideInHorizontally
import androidx.compose.animation.slideOutHorizontally
import androidx.compose.ui.unit.IntOffset
import androidx.navigation.NavType
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.rememberNavController
import androidx.navigation.navArgument
import com.cove.chat.CoveApp
import com.cove.chat.ui.screens.CallScreen
import com.cove.chat.ui.screens.ChannelListScreen
import com.cove.chat.ui.screens.ChatScreen
import com.cove.chat.ui.screens.LoginScreen
import com.cove.chat.ui.screens.ServerSelectScreen
import com.cove.chat.ui.screens.SettingsScreen

private const val NAV_MS = 240

@Composable
fun NavGraph() {
    val navController = rememberNavController()
    val prefs = CoveApp.instance.preferencesManager
    val callScope = androidx.compose.runtime.rememberCoroutineScope()

    // A server whose only call engine is one this client cannot speak (the removed unencrypted UDP audio format): say so instead of failing silently.
    fun openCall(route: String, singleTop: Boolean = false) {
        callScope.launch {
            val caps = CoveApp.instance.apiClient.getVersion().getOrNull()?.capabilities
            if (ApiStandard.callsNeedUdpClient(caps)) {
                I18nToast.make(CoveApp.instance, "This server uses an old call format that this version of Cove cannot join. Ask the server admin to update the server.", Toast.LENGTH_LONG).show()
            } else {
                navController.navigate(route) { launchSingleTop = singleTop }
            }
        }
    }

    val startDestination = when {
        !prefs.authToken.isNullOrBlank() -> "channels"
        prefs.hasServer -> "login"
        else -> "server"
    }

    // The server ended this device's session (terminated from another device): back to the login screen.
    LaunchedEffect(Unit) {
        CoveApp.instance.sessionEnded.collect {
            navController.resetTo(rootAfterSignOut(prefs.hasServer))
        }
    }

    // Notification tap: jump to that chat once logged in.
    val pending = OpenChatRequest.channelId
    LaunchedEffect(pending) {
        val id = pending ?: return@LaunchedEffect
        if (!prefs.authToken.isNullOrBlank()) {
            val name = java.net.URLEncoder.encode(OpenChatRequest.channelName.ifBlank { "Chat" }, "UTF-8")
            navController.navigate("chat/$id/$name") { launchSingleTop = true }
        }
        OpenChatRequest.channelId = null
    }

    // Incoming DM call: in-app dialog while foregrounded; Answer (here or from the notification) opens the call screen.
    val app = CoveApp.instance
    CallCoordinator.incoming?.let { call ->
        if (!prefs.authToken.isNullOrBlank()) {
            IncomingCallDialog(
                call,
                onAnswer = { CallCoordinator.answer(app, call) },
                onDecline = { CallCoordinator.decline(app, call.channelId) }
            )
        }
    }
    val answered = CallCoordinator.pendingAnswer
    LaunchedEffect(answered) {
        val call = answered ?: return@LaunchedEffect
        CallCoordinator.pendingAnswer = null
        if (!prefs.authToken.isNullOrBlank()) {
            val name = java.net.URLEncoder.encode(call.callerName, "UTF-8")
            openCall("call/${call.channelId}/$name/false", singleTop = true)
        }
    }

    // Whisper: incoming requests anywhere in the app, and the expiry chooser when starting one.
    val whisper = CoveApp.instance.whisperManager
    var startWhisperFor by remember { mutableStateOf<Pair<String, String>?>(null) }
    val whisperOn by CoveApp.instance.serverFeatures.whisper.collectAsState()
    whisper.invite?.takeIf { whisperOn }?.let { inv ->
        if (!prefs.authToken.isNullOrBlank()) {
            WhisperInviteDialog(
                invite = inv,
                onAccept = { val id = whisper.accept(inv); navController.navigate("whisper/$id") },
                onDecline = { whisper.decline(inv) }
            )
        }
    }
    startWhisperFor?.takeIf { whisperOn }?.let { (peerId, peerName) ->
        WhisperStartDialog(
            peerName = peerName,
            onDismiss = { startWhisperFor = null },
            onOpenSaved = whisper.savedSessionForPeer(peerId)?.let { saved -> { startWhisperFor = null; navController.navigate("whisper/${saved.id}") } },
            onStart = { mode ->
                val id = whisper.start(peerId, peerName, mode)
                startWhisperFor = null
                navController.navigate("whisper/$id")
            }
        )
    }

    // Accepted from the notification (or tapped "New Whisper message"): open that session once signed in.
    val openWhisper = whisper.openRequest
    LaunchedEffect(openWhisper) {
        val sid = openWhisper ?: return@LaunchedEffect
        whisper.openRequest = null
        if (!prefs.authToken.isNullOrBlank()) navController.navigate("whisper/$sid") { launchSingleTop = true }
    }
    LaunchedEffect(Unit) { if (!prefs.authToken.isNullOrBlank()) whisper.loadPersisted() }

    // Screens slide in over the previous one with no alpha at all. The default NavHost transition is a 700 ms crossfade of
    // two full-screen pages, which shows both half-transparent at once (the old screen ghosting through) and reads as a flicker.
    val slideSpec = tween<IntOffset>(NAV_MS, easing = FastOutSlowInEasing)
    NavHost(
        navController = navController,
        startDestination = startDestination,
        enterTransition = { slideInHorizontally(slideSpec) { it } },
        exitTransition = { slideOutHorizontally(slideSpec) { -it / 4 } },
        popEnterTransition = { slideInHorizontally(slideSpec) { -it / 4 } },
        popExitTransition = { slideOutHorizontally(slideSpec) { it } }
    ) {
        composable(
            route = "whisper/{sessionId}",
            arguments = listOf(navArgument("sessionId") { type = NavType.StringType })
        ) { entry ->
            WhisperScreen(sessionId = entry.arguments?.getString("sessionId").orEmpty(), onBack = { navController.popBackStack() })
        }

        composable("server") {
            ServerSelectScreen(
                onServerConfigured = {
                    navController.navigate("login") {
                        popUpTo("server") { inclusive = true }
                    }
                }
            )
        }

        composable("login") {
            LoginScreen(
                onLoginSuccess = {
                    BackgroundConnection.sync(CoveApp.instance)
                    navController.navigate("channels") {
                        popUpTo("login") { inclusive = true }
                    }
                },
                onChangeServer = {
                    CoveApp.instance.webSocketManager.disconnect()
                    navController.navigate("server") {
                        popUpTo("login") { inclusive = true }
                    }
                }
            )
        }

        composable("channels") {
            LaunchedEffect(Unit) { whisper.loadPersisted() }
            ChannelListScreen(
                onChannelSelected = { channelId, channelName ->
                    val encodedName = java.net.URLEncoder.encode(channelName, "UTF-8")
                    navController.navigate("chat/$channelId/$encodedName")
                },
                onOpenSettings = { navController.navigate("settings") }
            )
        }

        composable("settings") {
            SettingsScreen(
                onClose = { navController.popBackStack() },
                onStartWhisper = { id, name -> startWhisperFor = id to name },
                onOpenChat = { id, name ->
                    val enc = java.net.URLEncoder.encode(name, "UTF-8")
                    navController.navigate("chat/$id/$enc") { popUpTo("channels") }
                },
                onLogout = { navController.resetTo(rootAfterSignOut(prefs.hasServer)) }
            )
        }

        composable(
            route = "chat/{channelId}/{channelName}",
            arguments = listOf(
                navArgument("channelId") { type = NavType.StringType },
                navArgument("channelName") { type = NavType.StringType }
            )
        ) { backStackEntry ->
            val channelId = backStackEntry.arguments?.getString("channelId") ?: ""
            val rawName = backStackEntry.arguments?.getString("channelName") ?: ""
            val channelName = java.net.URLDecoder.decode(rawName, "UTF-8")

            ChatScreen(
                channelId = channelId,
                channelName = channelName,
                onBack = { navController.popBackStack() },
                onStartWhisper = { id, name -> startWhisperFor = id to name },
                onOpenChat = { id, name ->
                    val enc = java.net.URLEncoder.encode(name, "UTF-8")
                    navController.navigate("chat/$id/$enc") { launchSingleTop = true }
                },
                onStartCall = { withVideo ->
                    val encodedName = java.net.URLEncoder.encode(channelName, "UTF-8")
                    openCall("call/$channelId/$encodedName/$withVideo")
                },
                onCallIn = { id, name, withVideo ->
                    val encodedName = java.net.URLEncoder.encode(name, "UTF-8")
                    openCall("call/$id/$encodedName/$withVideo")
                }
            )
        }

        composable(
            route = "call/{channelId}/{channelName}/{withVideo}",
            arguments = listOf(
                navArgument("channelId") { type = NavType.StringType },
                navArgument("channelName") { type = NavType.StringType },
                navArgument("withVideo") { type = NavType.BoolType }
            )
        ) { backStackEntry ->
            val channelId = backStackEntry.arguments?.getString("channelId") ?: ""
            val rawName = backStackEntry.arguments?.getString("channelName") ?: ""
            val channelName = java.net.URLDecoder.decode(rawName, "UTF-8")
            val withVideo = backStackEntry.arguments?.getBoolean("withVideo") ?: false
            // Joining from anywhere stops any ringing for this channel.
            LaunchedEffect(channelId) { CallCoordinator.joined(CoveApp.instance, channelId) }

            CallScreen(
                channelId = channelId,
                channelName = channelName,
                withVideo = withVideo,
                onCallEnded = { navController.popBackStack() }
            )
        }
    }
}


/** Where the app lands after the session ends: the login screen, or server selection when no server is saved any more. */
internal fun rootAfterSignOut(hasServer: Boolean): String = if (hasServer) "login" else "server"

/**
 * Clears the whole back stack and shows [route]. `popUpTo(0)` is not a valid destination id: it could pop the root and
 * leave the NavHost with nothing to draw (a blank screen), so this pops up to the graph itself and, if the stack still
 * ended up empty, navigates to [route] again.
 */
internal fun androidx.navigation.NavController.resetTo(route: String) {
    navigate(route) { popUpTo(graph.id) { inclusive = true }; launchSingleTop = true }
    if (currentBackStackEntry == null) navigate(route)
}
