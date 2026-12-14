package id.imuii.aura

import okhttp3.MediaType.Companion.toMediaType
import okhttp3.MultipartBody
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import org.json.JSONArray
import org.json.JSONObject
import java.util.concurrent.TimeUnit

data class SupabaseSession(
    val accessToken: String,
    val userId: String,
    val email: String
)

data class ChatApiResult(
    val answer: String,
    val sources: List<String>,
    val latencyMs: Long
)

data class UploadKhsResult(
    val fileName: String,
    val extractedContent: String,
    val summary: String
)

object ApiClient {

    private val jsonMedia = "application/json; charset=utf-8".toMediaType()
    private val client = OkHttpClient.Builder()
        .connectTimeout(15, TimeUnit.SECONDS)
        .readTimeout(60, TimeUnit.SECONDS)
        .writeTimeout(30, TimeUnit.SECONDS)
        .build()

    fun getGoogleOAuthUrl(): String {
        val base = BuildConfig.SUPABASE_URL.trimEnd('/')
        return "$base/auth/v1/authorize?provider=google&redirect_to=aurauii%3A%2F%2Fauth%2Fcallback"
    }

    fun fetchSupabaseUser(accessToken: String): SupabaseSession? {
        val url = "${BuildConfig.SUPABASE_URL.trimEnd('/')}/auth/v1/user"
        val req = Request.Builder()
            .url(url)
            .addHeader("apikey", BuildConfig.SUPABASE_ANON_KEY)
            .addHeader("Authorization", "Bearer $accessToken")
            .get()
            .build()
        return runCatching {
            client.newCall(req).execute().use { resp ->
                if (!resp.isSuccessful) return null
                val obj = JSONObject(resp.body?.string() ?: return null)
                val uid = obj.optString("id", "")
                val email = obj.optString("email", "Mahasiswa UII")
                if (uid.isEmpty()) null else SupabaseSession(accessToken, uid, email)
            }
        }.getOrNull()
    }

    fun signInWithEmail(email: String, password: String): Result<SupabaseSession> {
        val url = "${BuildConfig.SUPABASE_URL.trimEnd('/')}/auth/v1/token?grant_type=password"
        val body = JSONObject()
            .put("email", email)
            .put("password", password)
            .toString()
            .toRequestBody(jsonMedia)
        val req = Request.Builder()
            .url(url)
            .addHeader("apikey", BuildConfig.SUPABASE_ANON_KEY)
            .post(body)
            .build()
        return runCatching {
            client.newCall(req).execute().use { resp ->
                val raw = resp.body?.string() ?: ""
                if (!resp.isSuccessful) {
                    val errObj = runCatching { JSONObject(raw) }.getOrNull()
                    val msg = errObj?.optString("error_description")
                        ?.ifEmpty { errObj.optString("msg", "Login gagal (${resp.code})") }
                        ?: "Login gagal (${resp.code})"
                    throw IllegalStateException(msg)
                }
                val obj = JSONObject(raw)
                val token = obj.getString("access_token")
                val userObj = obj.getJSONObject("user")
                SupabaseSession(
                    accessToken = token,
                    userId = userObj.getString("id"),
                    email = userObj.optString("email", email)
                )
            }
        }
    }

    fun askAuraChat(
        query: String,
        fileName: String? = null,
        fileContent: String? = null
    ): Result<ChatApiResult> {
        val url = "${BuildConfig.API_BASE_URL.trimEnd('/')}/api/chat"
        val payload = JSONObject().put("query", query)
        if (!fileName.isNullOrBlank()) payload.put("fileName", fileName)
        if (!fileContent.isNullOrBlank()) payload.put("fileContent", fileContent)

        val req = Request.Builder()
            .url(url)
            .post(payload.toString().toRequestBody(jsonMedia))
            .build()

        return runCatching {
            client.newCall(req).execute().use { resp ->
                val raw = resp.body?.string() ?: ""
                if (!resp.isSuccessful) throw IllegalStateException("HTTP ${resp.code}")
                val obj = JSONObject(raw)
                val answer = obj.optString("answer", "")
                if (answer.isBlank()) throw IllegalStateException("Respons kosong")
                val sources = mutableListOf<String>()
                val srcArr = obj.optJSONArray("sources") ?: JSONArray()
                for (i in 0 until srcArr.length()) {
                    val s = srcArr.optJSONObject(i)
                    val title = s?.optString("title", "") ?: ""
                    if (title.isNotBlank()) sources.add(title)
                }
                val metrics = obj.optJSONObject("metrics")
                val totalMs = metrics?.optLong("total_ms", 0L) ?: 0L
                ChatApiResult(answer, sources, totalMs)
            }
        }
    }

    fun predictAcademicRemoteOrLocal(p: AcademicProfile): MlPredictionResult {
        val url = "${BuildConfig.API_BASE_URL.trimEnd('/')}/api/ml/predict"
        val payload = JSONObject()
            .put("semester", p.semester)
            .put("sks_lulus", p.sksLulus)
            .put("ipk", p.ipk)
            .put("ips_terakhir", p.ipsTerakhir)
            .put("jumlah_nilai_d", p.jumlahNilaiD)
            .put("jumlah_nilai_e", p.jumlahNilaiE)
            .put("lulus_metopen", p.lulusMetopen)

        val remote = runCatching {
            val req = Request.Builder()
                .url(url)
                .post(payload.toString().toRequestBody(jsonMedia))
                .build()
            client.newCall(req).execute().use { resp ->
                if (!resp.isSuccessful) return@use null
                val obj = JSONObject(resp.body?.string() ?: return@use null)
                if (!obj.has("risk_class")) return@use null
                val blockers = jsonArrayToList(obj.optJSONArray("sempro_blockers"))
                val recs = jsonArrayToList(obj.optJSONArray("recommendations"))
                MlPredictionResult(
                    riskClass = obj.getInt("risk_class"),
                    riskLabel = obj.getString("risk_label"),
                    confidence = obj.getDouble("confidence"),
                    predictedGradSemester = obj.getDouble("predicted_grad_semester"),
                    maxSksNext = obj.getInt("max_sks_next_semester"),
                    eligibleSempro = obj.getBoolean("eligible_sempro"),
                    blockers = blockers,
                    recommendations = recs,
                    sourceEngine = "AURA Core Server KNN (k=5) + OLS Linear Regression"
                )
            }
        }.getOrNull()

        return remote ?: MlEngine.predictLocal(p)
    }

    fun classifyTopicRemoteOrLocal(query: String): TopicResult {
        val url = "${BuildConfig.API_BASE_URL.trimEnd('/')}/api/ml/classify"
        val payload = JSONObject().put("query", query)
        val remote = runCatching {
            val req = Request.Builder()
                .url(url)
                .post(payload.toString().toRequestBody(jsonMedia))
                .build()
            client.newCall(req).execute().use { resp ->
                if (!resp.isSuccessful) return@use null
                val obj = JSONObject(resp.body?.string() ?: return@use null)
                if (!obj.has("cluster_id")) return@use null
                TopicResult(
                    clusterId = obj.getInt("cluster_id"),
                    clusterName = obj.getString("cluster_name"),
                    confidence = obj.getDouble("confidence")
                )
            }
        }.getOrNull()
        return remote ?: MlEngine.classifyTopicLocal(query)
    }

    fun uploadStudentKhs(fileName: String, bytes: ByteArray): Result<UploadKhsResult> {
        val url = "${BuildConfig.API_BASE_URL.trimEnd('/')}/api/upload"
        val multipart = MultipartBody.Builder()
            .setType(MultipartBody.FORM)
            .addFormDataPart("type", "student_doc")
            .addFormDataPart("file", fileName, bytes.toRequestBody("application/octet-stream".toMediaType()))
            .build()
        val req = Request.Builder().url(url).post(multipart).build()
        return runCatching {
            client.newCall(req).execute().use { resp ->
                val raw = resp.body?.string() ?: ""
                if (!resp.isSuccessful) throw IllegalStateException("Upload gagal (HTTP ${resp.code})")
                val obj = JSONObject(raw)
                UploadKhsResult(
                    fileName = obj.optString("fileName", fileName),
                    extractedContent = obj.optString("extractedContent", ""),
                    summary = obj.optString("summary", "Berkas siap dianalisis di DPA Virtual.")
                )
            }
        }
    }

    fun syncMlPredictionToSupabase(
        session: SupabaseSession,
        profile: AcademicProfile,
        result: MlPredictionResult
    ): Boolean {
        val url = "${BuildConfig.SUPABASE_URL.trimEnd('/')}/rest/v1/ml_predictions"
        val payload = JSONObject()
            .put("user_id", session.userId)
            .put("source_platform", "mobile")
            .put("semester", profile.semester)
            .put("sks_lulus", profile.sksLulus)
            .put("ipk", profile.ipk)
            .put("ips_terakhir", profile.ipsTerakhir)
            .put("jumlah_nilai_d", profile.jumlahNilaiD)
            .put("jumlah_nilai_e", profile.jumlahNilaiE)
            .put("lulus_metopen", profile.lulusMetopen)
            .put("risk_class", result.riskClass)
            .put("risk_label", result.riskLabel)
            .put("confidence", result.confidence)
            .put("predicted_grad_semester", result.predictedGradSemester)
            .put("max_sks_next", result.maxSksNext)
            .put("eligible_sempro", result.eligibleSempro)

        val req = Request.Builder()
            .url(url)
            .addHeader("apikey", BuildConfig.SUPABASE_ANON_KEY)
            .addHeader("Authorization", "Bearer ${session.accessToken}")
            .addHeader("Prefer", "return=minimal")
            .post(payload.toString().toRequestBody(jsonMedia))
            .build()

        return runCatching {
            client.newCall(req).execute().use { it.isSuccessful }
        }.getOrDefault(false)
    }

    fun syncChatToSupabase(
        session: SupabaseSession,
        question: String,
        answer: String
    ): Boolean {
        val base = BuildConfig.SUPABASE_URL.trimEnd('/')
        return runCatching {
            // 1. Create chat_sessions row
            val sessPayload = JSONObject()
                .put("user_id", session.userId)
                .put("title", "[Mobile] ${question.take(45)}")
            val sessReq = Request.Builder()
                .url("$base/rest/v1/chat_sessions")
                .addHeader("apikey", BuildConfig.SUPABASE_ANON_KEY)
                .addHeader("Authorization", "Bearer ${session.accessToken}")
                .addHeader("Prefer", "return=representation")
                .post(sessPayload.toString().toRequestBody(jsonMedia))
                .build()

            val sessionId = client.newCall(sessReq).execute().use { resp ->
                if (!resp.isSuccessful) return@runCatching false
                val arr = JSONArray(resp.body?.string() ?: "[]")
                arr.optJSONObject(0)?.optString("id", "") ?: ""
            }
            if (sessionId.isBlank()) return@runCatching false

            // 2. Insert user + assistant messages
            val msgs = JSONArray()
                .put(
                    JSONObject()
                        .put("session_id", sessionId)
                        .put("user_id", session.userId)
                        .put("role", "user")
                        .put("content", question)
                )
                .put(
                    JSONObject()
                        .put("session_id", sessionId)
                        .put("user_id", session.userId)
                        .put("role", "assistant")
                        .put("content", answer)
                )

            val msgReq = Request.Builder()
                .url("$base/rest/v1/chat_messages")
                .addHeader("apikey", BuildConfig.SUPABASE_ANON_KEY)
                .addHeader("Authorization", "Bearer ${session.accessToken}")
                .addHeader("Prefer", "return=minimal")
                .post(msgs.toString().toRequestBody(jsonMedia))
                .build()
            client.newCall(msgReq).execute().use { it.isSuccessful }
        }.getOrDefault(false)
    }

    fun fetchSyncedHistory(session: SupabaseSession): String {
        val base = BuildConfig.SUPABASE_URL.trimEnd('/')
        val sb = StringBuilder()

        // Fetch recent chat sessions
        runCatching {
            val req = Request.Builder()
                .url("$base/rest/v1/chat_sessions?select=title,created_at&order=created_at.desc&limit=5")
                .addHeader("apikey", BuildConfig.SUPABASE_ANON_KEY)
                .addHeader("Authorization", "Bearer ${session.accessToken}")
                .get()
                .build()
            client.newCall(req).execute().use { resp ->
                if (resp.isSuccessful) {
                    val arr = JSONArray(resp.body?.string() ?: "[]")
                    sb.append("Riwayat Chat Tersinkronisasi (${arr.length()} terbaru):\n")
                    for (i in 0 until arr.length()) {
                        val o = arr.getJSONObject(i)
                        sb.append("• ${o.optString("title", "Percakapan")}\n")
                    }
                }
            }
        }

        // Fetch recent ML predictions
        runCatching {
            val req = Request.Builder()
                .url("$base/rest/v1/ml_predictions?select=source_platform,semester,sks_lulus,ipk,risk_label,predicted_grad_semester&order=created_at.desc&limit=5")
                .addHeader("apikey", BuildConfig.SUPABASE_ANON_KEY)
                .addHeader("Authorization", "Bearer ${session.accessToken}")
                .get()
                .build()
            client.newCall(req).execute().use { resp ->
                if (resp.isSuccessful) {
                    val arr = JSONArray(resp.body?.string() ?: "[]")
                    sb.append("\nRiwayat Prediksi ML Mobile ↔ Web (${arr.length()} terbaru):\n")
                    for (i in 0 until arr.length()) {
                        val o = arr.getJSONObject(i)
                        sb.append(
                            "• [${o.optString("source_platform", "web").uppercase()}] " +
                                "Sem ${o.optInt("semester")} · ${o.optInt("sks_lulus")} SKS · " +
                                "IPK ${o.optDouble("ipk")} -> ${o.optString("risk_label")} " +
                                "(Est. Lulus Sem ${"%.1f".format(o.optDouble("predicted_grad_semester"))})\n"
                        )
                    }
                }
            }
        }

        return sb.toString().ifBlank { "Belum ada data sinkronisasi pada akun ini." }
    }

    private fun jsonArrayToList(arr: JSONArray?): List<String> {
        if (arr == null) return emptyList()
        return List(arr.length()) { i -> arr.optString(i, "") }.filter { it.isNotBlank() }
    }
}
