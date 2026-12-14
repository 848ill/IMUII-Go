package id.imuii.aura

import android.content.Intent
import android.net.Uri
import android.os.Bundle
import android.provider.OpenableColumns
import android.view.View
import android.widget.Button
import android.widget.CheckBox
import android.widget.EditText
import android.widget.LinearLayout
import android.widget.ScrollView
import android.widget.TextView
import android.widget.Toast
import androidx.activity.result.contract.ActivityResultContracts
import androidx.appcompat.app.AppCompatActivity
import androidx.browser.customtabs.CustomTabsIntent
import androidx.core.content.ContextCompat
import androidx.lifecycle.lifecycleScope
import com.google.android.material.bottomnavigation.BottomNavigationView
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

class MainActivity : AppCompatActivity() {

    private var currentSession: SupabaseSession? = null
    private var attachedFileName: String? = null
    private var attachedFileContent: String? = null

    private lateinit var tvSyncBadge: TextView
    private lateinit var tvTopicBadge: TextView
    private lateinit var scrollChat: ScrollView
    private lateinit var chatContainer: LinearLayout
    private lateinit var etChatQuery: EditText
    private lateinit var btnSendChat: Button

    private lateinit var tvMlResult: TextView
    private lateinit var tvKhsStatus: TextView
    private lateinit var btnAnalyzeKhsInChat: Button

    private lateinit var tvAccountInfo: TextView
    private lateinit var tvSyncHistory: TextView
    private lateinit var btnLogout: Button
    private lateinit var bottomNav: BottomNavigationView

    private val khsPicker = registerForActivityResult(ActivityResultContracts.OpenDocument()) { uri: Uri? ->
        if (uri != null) handleSelectedKhs(uri)
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContentView(R.layout.activity_main)

        tvSyncBadge = findViewById(R.id.tvSyncBadge)
        tvTopicBadge = findViewById(R.id.tvTopicBadge)
        scrollChat = findViewById(R.id.scrollChat)
        chatContainer = findViewById(R.id.chatMessagesContainer)
        etChatQuery = findViewById(R.id.etChatQuery)
        btnSendChat = findViewById(R.id.btnSendChat)

        tvMlResult = findViewById(R.id.tvMlResult)
        tvKhsStatus = findViewById(R.id.tvKhsStatus)
        btnAnalyzeKhsInChat = findViewById(R.id.btnAnalyzeKhsInChat)

        tvAccountInfo = findViewById(R.id.tvAccountInfo)
        tvSyncHistory = findViewById(R.id.tvSyncHistory)
        btnLogout = findViewById(R.id.btnLogout)
        bottomNav = findViewById(R.id.bottomNav)

        setupNavigation()
        setupChatActions()
        setupMlActions()
        setupKhsActions()
        setupAccountActions()
        restoreSession()

        appendChatBubble(
            sender = "AURA UII",
            message = "Assalamu'alaikum! Saya AURA UII Mobile. Ajukan pertanyaan regulasi akademik UII, cek KHS, atau gunakan tab Prediksi ML (KNN + Regresi Linear). Login Google di tab Akun agar riwayat tersinkron ke Web aura.imuii.id.",
            isUser = false
        )

        handleAuthCallbackIntent(intent)
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        handleAuthCallbackIntent(intent)
    }

    private fun setupNavigation() {
        val tabChat = findViewById<View>(R.id.tabChat)
        val tabMl = findViewById<View>(R.id.tabMl)
        val tabKhs = findViewById<View>(R.id.tabKhs)
        val tabAccount = findViewById<View>(R.id.tabAccount)

        bottomNav.setOnItemSelectedListener { item ->
            tabChat.visibility = if (item.itemId == R.id.nav_chat) View.VISIBLE else View.GONE
            tabMl.visibility = if (item.itemId == R.id.nav_ml) View.VISIBLE else View.GONE
            tabKhs.visibility = if (item.itemId == R.id.nav_khs) View.VISIBLE else View.GONE
            tabAccount.visibility = if (item.itemId == R.id.nav_account) View.VISIBLE else View.GONE
            true
        }
    }

    private fun setupChatActions() {
        btnSendChat.setOnClickListener {
            val query = etChatQuery.text.toString().trim()
            if (query.isEmpty()) return@setOnClickListener
            etChatQuery.setText("")
            sendChatMessage(query)
        }
    }

    private fun sendChatMessage(query: String) {
        appendChatBubble("Anda", query, isUser = true)
        btnSendChat.isEnabled = false

        lifecycleScope.launch {
            val topic = withContext(Dispatchers.IO) { ApiClient.classifyTopicRemoteOrLocal(query) }
            tvTopicBadge.text =
                "Naive Bayes: Kluster ${topic.clusterId} — ${topic.clusterName} (${"%.1f".format(topic.confidence * 100)}%)"

            val apiRes = withContext(Dispatchers.IO) {
                ApiClient.askAuraChat(query, attachedFileName, attachedFileContent)
            }

            val answerText = apiRes.fold(
                onSuccess = { res ->
                    val srcLine = if (res.sources.isNotEmpty()) {
                        "\n\nSumber Resmi: ${res.sources.distinct().joinToString(" | ")}"
                    } else ""
                    "${res.answer}$srcLine"
                },
                onFailure = { err ->
                    "Klasifikasi Naive Bayes berhasil (Kluster ${topic.clusterId}: ${topic.clusterName}), namun koneksi ke server RAG (${BuildConfig.API_BASE_URL}) gagal: ${err.message}.\n\n" +
                        "Pastikan server aktif. Anda tetap dapat menjalankan Prediksi ML KNN + Regresi Linear secara instan di tab Prediksi ML."
                }
            )

            appendChatBubble("AURA UII", answerText, isUser = false)
            btnSendChat.isEnabled = true

            val sess = currentSession
            if (sess != null) {
                withContext(Dispatchers.IO) {
                    ApiClient.syncChatToSupabase(sess, query, answerText)
                }
            }
        }
    }

    private fun setupMlActions() {
        findViewById<Button>(R.id.btnRunMl).setOnClickListener {
            val profile = AcademicProfile(
                semester = findViewById<EditText>(R.id.etSemester).text.toString().toIntOrNull()?.coerceIn(1, 14) ?: 6,
                sksLulus = findViewById<EditText>(R.id.etSks).text.toString().toIntOrNull()?.coerceIn(0, 200) ?: 110,
                ipk = findViewById<EditText>(R.id.etIpk).text.toString().toDoubleOrNull()?.coerceIn(0.0, 4.0) ?: 3.20,
                ipsTerakhir = findViewById<EditText>(R.id.etIps).text.toString().toDoubleOrNull()?.coerceIn(0.0, 4.0) ?: 3.30,
                jumlahNilaiD = findViewById<EditText>(R.id.etNilaiD).text.toString().toIntOrNull()?.coerceAtLeast(0) ?: 0,
                jumlahNilaiE = findViewById<EditText>(R.id.etNilaiE).text.toString().toIntOrNull()?.coerceAtLeast(0) ?: 0,
                lulusMetopen = findViewById<CheckBox>(R.id.cbMetopen).isChecked
            )

            tvMlResult.text = "Menjalankan inferensi KNN (k=5) + Multiple Linear Regression..."
            lifecycleScope.launch {
                val res = withContext(Dispatchers.IO) {
                    ApiClient.predictAcademicRemoteOrLocal(profile)
                }

                var syncNote = "Belum tersinkron (login Google di tab Akun untuk sync ke Web)."
                val sess = currentSession
                if (sess != null) {
                    val ok = withContext(Dispatchers.IO) {
                        ApiClient.syncMlPredictionToSupabase(sess, profile, res)
                    }
                    syncNote = if (ok) {
                        "Tersinkron ke Supabase (source: mobile) — langsung tampil di Web /ml!"
                    } else {
                        "Prediksi selesai. Pastikan tabel ml_predictions sudah dimigrasi di Supabase."
                    }
                }

                val sb = StringBuilder()
                sb.append("Status Risiko (KNN k=5): ${res.riskLabel}\n")
                sb.append("Keyakinan Model: ${"%.1f".format(res.confidence * 100)}%\n")
                sb.append("Estimasi Lulus (Regresi Linear): Semester ${"%.1f".format(res.predictedGradSemester)}\n")
                sb.append("Kuota Maks. SKS Semester Depan: ${res.maxSksNext} SKS\n")
                sb.append("Kelayakan Seminar Proposal: ${if (res.eligibleSempro) "LAYAK" else "BELUM LAYAK"}\n")
                if (res.blockers.isNotEmpty()) {
                    sb.append("\nKendala Sempro:\n")
                    res.blockers.forEach { sb.append("• $it\n") }
                }
                sb.append("\nRekomendasi DPA Virtual:\n")
                res.recommendations.forEach { sb.append("• $it\n") }
                sb.append("\nEngine: ${res.sourceEngine}\n")
                sb.append("Sync: $syncNote")

                tvMlResult.text = sb.toString()
            }
        }
    }

    private fun setupKhsActions() {
        findViewById<Button>(R.id.btnPickKhs).setOnClickListener {
            khsPicker.launch(arrayOf("application/pdf", "text/plain", "text/csv"))
        }
        btnAnalyzeKhsInChat.setOnClickListener {
            bottomNav.selectedItemId = R.id.nav_chat
            sendChatMessage("Berdasarkan berkas KHS/Transkrip terlampir (${attachedFileName ?: "berkas"}), apakah saya sudah memenuhi syarat Seminar Proposal FTI UII dan apa rekomendasi studi saya?")
        }
    }

    private fun handleSelectedKhs(uri: Uri) {
        val fileName = resolveFileName(uri) ?: "khs_mahasiswa.pdf"
        tvKhsStatus.text = "Membaca berkas $fileName di memori..."

        lifecycleScope.launch {
            val bytes = withContext(Dispatchers.IO) {
                contentResolver.openInputStream(uri)?.use { it.readBytes() }
            }
            if (bytes == null || bytes.isEmpty()) {
                tvKhsStatus.text = "Gagal membaca berkas."
                return@launch
            }

            val uploadRes = withContext(Dispatchers.IO) {
                ApiClient.uploadStudentKhs(fileName, bytes)
            }
            uploadRes.fold(
                onSuccess = { res ->
                    attachedFileName = res.fileName
                    attachedFileContent = res.extractedContent
                    tvKhsStatus.text = "Berkas diproses Zero-Persistence di RAM!\nFile: ${res.fileName}\n\n${res.summary}"
                    btnAnalyzeKhsInChat.isEnabled = true
                },
                onFailure = {
                    // Local fallback for plain text/csv when offline
                    val preview = bytes.decodeToString().take(1500)
                    attachedFileName = fileName
                    attachedFileContent = preview
                    tvKhsStatus.text = "Berkas $fileName (${bytes.size} bytes) dimuat di memori lokal perangkat.\nSiap dikirim ke Chat DPA Virtual."
                    btnAnalyzeKhsInChat.isEnabled = true
                }
            )
        }
    }

    private fun setupAccountActions() {
        findViewById<Button>(R.id.btnGoogleLogin).setOnClickListener {
            val oauthUrl = ApiClient.getGoogleOAuthUrl()
            CustomTabsIntent.Builder().build().launchUrl(this, Uri.parse(oauthUrl))
        }

        findViewById<Button>(R.id.btnEmailLogin).setOnClickListener {
            val email = findViewById<EditText>(R.id.etEmail).text.toString().trim()
            val pass = findViewById<EditText>(R.id.etPassword).text.toString()
            if (email.isEmpty() || pass.isEmpty()) {
                Toast.makeText(this, "Isi email dan kata sandi terlebih dahulu", Toast.LENGTH_SHORT).show()
                return@setOnClickListener
            }
            lifecycleScope.launch {
                val res = withContext(Dispatchers.IO) { ApiClient.signInWithEmail(email, pass) }
                res.fold(
                    onSuccess = { session ->
                        saveAndApplySession(session)
                        Toast.makeText(this@MainActivity, "Login berhasil: ${session.email}", Toast.LENGTH_SHORT).show()
                    },
                    onFailure = { err ->
                        Toast.makeText(this@MainActivity, err.message ?: "Login gagal", Toast.LENGTH_LONG).show()
                    }
                )
            }
        }

        findViewById<Button>(R.id.btnOpenWeb).setOnClickListener {
            CustomTabsIntent.Builder().build().launchUrl(this, Uri.parse(BuildConfig.API_BASE_URL))
        }

        findViewById<Button>(R.id.btnRefreshSync).setOnClickListener {
            refreshSyncHistory()
        }

        btnLogout.setOnClickListener {
            getSharedPreferences("aura_auth", MODE_PRIVATE).edit().clear().apply()
            currentSession = null
            updateAuthUi()
            tvSyncHistory.text = "Anda telah keluar dari akun."
        }
    }

    private fun handleAuthCallbackIntent(intent: Intent?) {
        val data: Uri = intent?.data ?: return
        if (data.scheme != "aurauii") return
        val fragment = data.fragment ?: data.encodedQuery ?: return
        val params = fragment.split("&").mapNotNull { part ->
            val kv = part.split("=", limit = 2)
            if (kv.size == 2) kv[0] to Uri.decode(kv[1]) else null
        }.toMap()

        val accessToken = params["access_token"] ?: return
        lifecycleScope.launch {
            val session = withContext(Dispatchers.IO) { ApiClient.fetchSupabaseUser(accessToken) }
            if (session != null) {
                saveAndApplySession(session)
                Toast.makeText(this@MainActivity, "Google Login berhasil: ${session.email}", Toast.LENGTH_SHORT).show()
            }
        }
    }

    private fun saveAndApplySession(session: SupabaseSession) {
        currentSession = session
        getSharedPreferences("aura_auth", MODE_PRIVATE).edit()
            .putString("token", session.accessToken)
            .putString("uid", session.userId)
            .putString("email", session.email)
            .apply()
        updateAuthUi()
        refreshSyncHistory()
    }

    private fun restoreSession() {
        val prefs = getSharedPreferences("aura_auth", MODE_PRIVATE)
        val token = prefs.getString("token", null)
        val uid = prefs.getString("uid", null)
        val email = prefs.getString("email", null)
        if (!token.isNullOrBlank() && !uid.isNullOrBlank() && !email.isNullOrBlank()) {
            currentSession = SupabaseSession(token, uid, email)
        }
        updateAuthUi()
    }

    private fun updateAuthUi() {
        val sess = currentSession
        if (sess != null) {
            tvSyncBadge.text = "Synced"
            tvSyncBadge.setTextColor(ContextCompat.getColor(this, R.color.accent_emerald))
            tvAccountInfo.text = "Terhubung ke Supabase sebagai:\n${sess.email}\nUID: ${sess.userId}\n\nRiwayat Chat & Prediksi ML otomatis tersinkronisasi dengan Web App (${BuildConfig.API_BASE_URL})."
            btnLogout.visibility = View.VISIBLE
        } else {
            tvSyncBadge.text = "Mode Tamu"
            tvSyncBadge.setTextColor(ContextCompat.getColor(this, R.color.accent_amber))
            tvAccountInfo.text = "Status: Belum masuk. Login dengan Google Workspace / akun Supabase yang sama dengan Web App (${BuildConfig.API_BASE_URL}) agar riwayat chat & prediksi ML tersinkronisasi."
            btnLogout.visibility = View.GONE
        }
    }

    private fun refreshSyncHistory() {
        val sess = currentSession
        if (sess == null) {
            tvSyncHistory.text = "Silakan login Google atau Email terlebih dahulu untuk melihat data sinkronisasi Supabase."
            return
        }
        tvSyncHistory.text = "Memuat data sinkronisasi Mobile ↔ Web dari Supabase..."
        lifecycleScope.launch {
            val text = withContext(Dispatchers.IO) { ApiClient.fetchSyncedHistory(sess) }
            tvSyncHistory.text = text
        }
    }

    private fun appendChatBubble(sender: String, message: String, isUser: Boolean) {
        val tv = TextView(this).apply {
            text = "$sender\n$message"
            textSize = 13.5f
            setTextColor(ContextCompat.getColor(context, R.color.text_primary))
            setBackgroundColor(
                ContextCompat.getColor(
                    context,
                    if (isUser) R.color.surface_elevated else R.color.surface_panel
                )
            )
            setPadding(28, 22, 28, 22)
            val lp = LinearLayout.LayoutParams(
                LinearLayout.LayoutParams.MATCH_PARENT,
                LinearLayout.LayoutParams.WRAP_CONTENT
            )
            lp.setMargins(if (isUser) 48 else 0, 0, if (isUser) 0 else 48, 18)
            layoutParams = lp
        }
        chatContainer.addView(tv)
        scrollChat.post { scrollChat.fullScroll(View.FOCUS_DOWN) }
    }

    private fun resolveFileName(uri: Uri): String? {
        return contentResolver.query(uri, null, null, null, null)?.use { cursor ->
            val idx = cursor.getColumnIndex(OpenableColumns.DISPLAY_NAME)
            if (idx >= 0 && cursor.moveToFirst()) cursor.getString(idx) else null
        }
    }
}
