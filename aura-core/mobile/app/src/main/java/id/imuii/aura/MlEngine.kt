package id.imuii.aura

import java.util.Random
import kotlin.math.abs
import kotlin.math.exp
import kotlin.math.ln
import kotlin.math.max
import kotlin.math.min
import kotlin.math.round
import kotlin.math.sqrt

data class AcademicProfile(
    val semester: Int,
    val sksLulus: Int,
    val ipk: Double,
    val ipsTerakhir: Double,
    val jumlahNilaiD: Int,
    val jumlahNilaiE: Int,
    val lulusMetopen: Boolean
)

data class MlPredictionResult(
    val riskClass: Int,
    val riskLabel: String,
    val confidence: Double,
    val predictedGradSemester: Double,
    val maxSksNext: Int,
    val eligibleSempro: Boolean,
    val blockers: List<String>,
    val recommendations: List<String>,
    val sourceEngine: String
)

data class TopicResult(
    val clusterId: Int,
    val clusterName: String,
    val confidence: Double
)

/**
 * On-device Pure Kotlin Classical ML Engine (Standardized KNN k=5 + OLS Linear Regression + Naive Bayes)
 * Mirrors aura-core/internal/ml so predictions work seamlessly both online and offline.
 */
object MlEngine {

    private data class TrainingRow(
        val features: DoubleArray,
        val riskClass: Int,
        val gradSem: Double
    )

    private val riskLabels = mapOf(
        0 to "Lulus Tepat Waktu (Aman)",
        1 to "Perlu Pendampingan DPA (Waspada)",
        2 to "Berisiko Evaluasi / DO (Kritis)"
    )

    private val clusterNames = mapOf(
        1 to "Prasyarat Seminar Proposal Skripsi",
        2 to "Beban SKS Semester & IPS",
        3 to "Masa Berlaku SK & Dosen Pembimbing",
        4 to "Batas Turnitin & Plagiarisme",
        5 to "Yudisium & Evaluasi Batas Studi"
    )

    private val clusterKeywords = mapOf(
        1 to listOf("sempro", "proposal", "seminar", "110", "metopen", "metodologi", "penelitian", "prasyarat", "draf", "tanda", "tangan"),
        2 to listOf("ips", "beban", "jatah", "sks", "ambil", "semester", "depan", "24", "21", "18", "15", "12", "krs"),
        3 to listOf("sk", "pembimbing", "dosen", "berlaku", "perpanjang", "perpanjangan", "bulan", "logbook", "bimbingan", "mundur"),
        4 to listOf("turnitin", "similarity", "plagiarisme", "plagiasi", "persen", "20", "daftar", "pustaka", "kutipan", "quotes", "cek"),
        5 to listOf("yudisium", "kelulusan", "wisuda", "144", "toefl", "cept", "dppai", "hafalan", "evaluasi", "drop", "do", "batas", "studi")
    )

    private val trainingRows: List<TrainingRow>
    private val means = DoubleArray(7)
    private val stds = DoubleArray(7)
    private val normX: List<DoubleArray>
    private val regWeights: DoubleArray

    init {
        val rng = Random(23523270L)
        val rows = ArrayList<TrainingRow>(180)

        // Class 0: Lulus Tepat Waktu
        repeat(60) {
            val sem = 2 + rng.nextInt(7)
            val sks = min(144.0, round(sem * (18.5 + rng.nextDouble() * 4.0))).toInt()
            val ipk = clamp(2.85 + rng.nextDouble() * 1.10, 2.85, 4.00)
            val ips = clamp(ipk + (rng.nextDouble() - 0.45) * 0.40, 2.60, 4.00)
            val d = rng.nextInt(2)
            val e = 0
            val met = if (sem >= 6) 1.0 else 0.0
            val rem = max(0.0, 144.0 - sks)
            val rate = if (ips < 3.0) 18.5 else 21.0
            val grad = clamp(max(7.5, sem + rem / rate), 7.0, 9.0)
            rows.add(TrainingRow(doubleArrayOf(sem.toDouble(), sks.toDouble(), ipk, ips, d.toDouble(), e.toDouble(), met), 0, grad))
        }
        // Class 1: Perlu Pendampingan DPA
        repeat(60) {
            val sem = 3 + rng.nextInt(8)
            val sks = min(138.0, round(sem * (13.5 + rng.nextDouble() * 4.0))).toInt()
            val ipk = clamp(2.15 + rng.nextDouble() * 0.72, 2.10, 2.90)
            val ips = clamp(ipk + (rng.nextDouble() - 0.5) * 0.55, 1.85, 3.15)
            val d = 1 + rng.nextInt(4)
            val e = if (rng.nextDouble() < 0.45) 1 else 0
            val met = if (sem >= 7 && rng.nextDouble() > 0.35) 1.0 else 0.0
            val rem = max(6.0, 144.0 - sks + e * 3.0)
            val rate = if (ips < 2.25) 14.5 else 17.0
            val grad = clamp(sem + rem / rate + e * 0.4 + if (met == 0.0) 0.5 else 0.0, 9.0, 12.2)
            rows.add(TrainingRow(doubleArrayOf(sem.toDouble(), sks.toDouble(), ipk, ips, d.toDouble(), e.toDouble(), met), 1, grad))
        }
        // Class 2: Berisiko Evaluasi / DO
        repeat(60) {
            val sem = 4 + rng.nextInt(9)
            val sks = min(115.0, round(sem * (7.5 + rng.nextDouble() * 4.2))).toInt()
            val ipk = clamp(1.25 + rng.nextDouble() * 0.85, 1.15, 2.15)
            val ips = clamp(ipk + (rng.nextDouble() - 0.55) * 0.55, 1.00, 2.20)
            val d = 3 + rng.nextInt(6)
            val e = 1 + rng.nextInt(4)
            val met = if (sem >= 9 && rng.nextDouble() > 0.65) 1.0 else 0.0
            val rem = max(18.0, 144.0 - sks + e * 3.0)
            val rate = if (ips < 1.75) 11.0 else 13.0
            val grad = clamp(sem + rem / rate + e * 0.35, 11.5, 15.0)
            rows.add(TrainingRow(doubleArrayOf(sem.toDouble(), sks.toDouble(), ipk, ips, d.toDouble(), e.toDouble(), met), 2, grad))
        }

        trainingRows = rows
        val n = rows.size
        for (j in 0 until 7) {
            var s = 0.0
            for (r in rows) s += r.features[j]
            means[j] = s / n
            var sq = 0.0
            for (r in rows) {
                val diff = r.features[j] - means[j]
                sq += diff * diff
            }
            stds[j] = max(1e-9, sqrt(sq / n))
        }

        normX = rows.map { r ->
            DoubleArray(7) { j -> (r.features[j] - means[j]) / stds[j] }
        }

        // OLS Normal Equation for Multiple Linear Regression
        val p = 8
        val xtx = Array(p) { DoubleArray(p) }
        val xty = DoubleArray(p)
        for (i in 0 until n) {
            val row = DoubleArray(p)
            row[0] = 1.0
            for (j in 0 until 7) row[j + 1] = normX[i][j]
            val y = rows[i].gradSem
            for (a in 0 until p) {
                xty[a] += row[a] * y
                for (b in 0 until p) xtx[a][b] += row[a] * row[b]
            }
        }
        for (a in 1 until p) xtx[a][a] += 1e-4
        regWeights = solveLinearSystem(xtx, xty)
    }

    fun classifyTopicLocal(query: String): TopicResult {
        val tokens = query.lowercase().replace(Regex("[^a-z0-9]+"), " ").split(" ").filter { it.length >= 2 }
        val logScores = HashMap<Int, Double>()
        var maxScore = Double.NEGATIVE_INFINITY
        for ((cid, kwList) in clusterKeywords) {
            val kwSet = kwList.toSet()
            var lp = ln(0.2)
            for (tok in tokens) {
                val hit = if (kwSet.contains(tok)) 6.0 else 1.0
                lp += ln(hit / (kwSet.size + 12.0))
            }
            logScores[cid] = lp
            if (lp > maxScore) maxScore = lp
        }
        var sumExp = 0.0
        val exps = HashMap<Int, Double>()
        for ((cid, lp) in logScores) {
            val e = exp(lp - maxScore)
            exps[cid] = e
            sumExp += e
        }
        val best = exps.maxByOrNull { it.value }!!
        return TopicResult(
            clusterId = best.key,
            clusterName = clusterNames[best.key] ?: "Regulasi Umum UII",
            confidence = best.value / sumExp
        )
    }

    fun predictLocal(p: AcademicProfile): MlPredictionResult {
        val raw = doubleArrayOf(
            p.semester.toDouble(),
            p.sksLulus.toDouble(),
            p.ipk,
            p.ipsTerakhir,
            p.jumlahNilaiD.toDouble(),
            p.jumlahNilaiE.toDouble(),
            if (p.lulusMetopen) 1.0 else 0.0
        )
        val z = DoubleArray(7) { j -> (raw[j] - means[j]) / stds[j] }

        val dists = trainingRows.indices.map { i ->
            var sq = 0.0
            for (j in 0 until 7) {
                val d = z[j] - normX[i][j]
                sq += d * d
            }
            Pair(i, sqrt(sq))
        }.sortedBy { it.second }.take(5)

        val votes = doubleArrayOf(0.0, 0.0, 0.0)
        var totalW = 0.0
        for ((idx, dist) in dists) {
            val w = 1.0 / (dist + 1e-3)
            votes[trainingRows[idx].riskClass] += w
            totalW += w
        }
        var bestClass = 0
        for (c in 1..2) {
            if (votes[c] > votes[bestClass]) bestClass = c
        }
        val conf = if (totalW > 0) votes[bestClass] / totalW else 0.5

        var gradPred = regWeights[0]
        for (j in 0 until 7) gradPred += regWeights[j + 1] * z[j]
        gradPred = clamp(gradPred, p.semester.toDouble(), 16.0)

        val maxSks = when {
            p.ipsTerakhir >= 3.00 -> 24
            p.ipsTerakhir >= 2.50 -> 21
            p.ipsTerakhir >= 2.00 -> 18
            p.ipsTerakhir >= 1.50 -> 15
            else -> 12
        }

        val blockers = mutableListOf<String>()
        if (p.sksLulus < 110) blockers.add("SKS lulus baru ${p.sksLulus} (min. 110 SKS)")
        if (p.ipk < 2.00) blockers.add("IPK ${"%.2f".format(p.ipk)} (min. 2.00)")
        if (p.jumlahNilaiE > 0) blockers.add("Masih ada ${p.jumlahNilaiE} nilai E (wajib 0)")
        if (!p.lulusMetopen) blockers.add("Belum lulus Metodologi Penelitian")
        val eligible = blockers.isEmpty()

        val recs = mutableListOf(
            "Jatah maksimal beban SKS semester depan berdasarkan IPS ${"%.2f".format(p.ipsTerakhir)}: $maxSks SKS [Pedoman Akademik UII]."
        )
        if (eligible) {
            recs.add("Memenuhi seluruh prasyarat Seminar Proposal FTI UII. Siapkan draf proposal dan tanda tangan dosen pembimbing.")
        } else {
            recs.add("Belum layak Sempro (${blockers.size} kendala): ${blockers.joinToString("; ")}.")
        }
        if (bestClass == 2) {
            recs.add("Peringatan KNN Risiko Tinggi: prioritaskan perbaikan nilai E/D dan segera konsultasi dengan DPA.")
        }

        return MlPredictionResult(
            riskClass = bestClass,
            riskLabel = riskLabels[bestClass] ?: "Aman",
            confidence = conf,
            predictedGradSemester = gradPred,
            maxSksNext = maxSks,
            eligibleSempro = eligible,
            blockers = blockers,
            recommendations = recs,
            sourceEngine = "On-Device KNN (k=5) + OLS Linear Regression"
        )
    }

    private fun solveLinearSystem(a: Array<DoubleArray>, b: DoubleArray): DoubleArray {
        val n = b.size
        val aug = Array(n) { i -> DoubleArray(n + 1) { j -> if (j < n) a[i][j] else b[i] } }
        for (col in 0 until n) {
            var pivot = col
            for (row in col + 1 until n) {
                if (abs(aug[row][col]) > abs(aug[pivot][col])) pivot = row
            }
            val tmp = aug[col]
            aug[col] = aug[pivot]
            aug[pivot] = tmp
            val diag = aug[col][col]
            if (abs(diag) < 1e-12) continue
            for (j in col..n) aug[col][j] /= diag
            for (row in 0 until n) {
                if (row == col) continue
                val f = aug[row][col]
                for (j in col..n) aug[row][j] -= f * aug[col][j]
            }
        }
        return DoubleArray(n) { i -> aug[i][n] }
    }

    private fun clamp(v: Double, lo: Double, hi: Double): Double = max(lo, min(hi, v))
}
