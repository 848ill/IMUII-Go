#!/usr/bin/env python3
"""
Generator Laporan Progres Proyek Besar Tahap Implementasi
Mata Kuliah: Fundamen Sains Data (FSD)
Produk: AURA UII (Academic Universal Regulatory Assistant)
Mahasiswa: Muhammad Nabil Hanif (NIM 23523270)
"""

import os
import shutil
import subprocess
from docx import Document
from docx.shared import Pt, RGBColor, Cm
from docx.enum.text import WD_ALIGN_PARAGRAPH
from docx.enum.table import WD_TABLE_ALIGNMENT, WD_ALIGN_VERTICAL
from docx.oxml import OxmlElement, parse_xml
from docx.oxml.ns import nsdecls, qn

OUTPUT_DOCX = "/Users/hanifadam/AURAUII/aura-core/LAPORAN_PROGRES_FSD_IMPLEMENTASI_AURA_UII.docx"
GDRIVE_DIR = "/Users/hanifadam/Library/CloudStorage/GoogleDrive-hanifenha311@gmail.com/My Drive/Skripsi 2026_Hanif_23523270"

COLOR_BLACK = RGBColor(15, 23, 42)
COLOR_MUTED = RGBColor(71, 85, 105)
COLOR_ACCENT = RGBColor(14, 116, 144)
HEX_HEADER = "0F172A"
HEX_ZEBRA = "F8FAFC"
HEX_BORDER = "CBD5E1"
HEX_CALLOUT_BG = "F1F5F9"
HEX_CALLOUT_BORDER = "0E7490"

REPO_URL = "https://github.com/848ill/IMUII-Go"
WEB_URL = "https://aura.imuii.id"
APK_URL = "https://github.com/848ill/IMUII-Go/releases/download/v1.0-fsd-mobile/AURA-UII-Mobile.apk"


def set_cell_margins(cell, top=90, bottom=90, left=110, right=110):
    tcPr = cell._tc.get_or_add_tcPr()
    tcMar = OxmlElement("w:tcMar")
    for m, val in [("top", top), ("bottom", bottom), ("left", left), ("right", right)]:
        node = OxmlElement(f"w:{m}")
        node.set(qn("w:w"), str(val))
        node.set(qn("w:type"), "dxa")
        tcMar.append(node)
    tcPr.append(tcMar)


def set_cell_shading(cell, color_hex):
    shading = parse_xml(f'<w:shd {nsdecls("w")} w:fill="{color_hex}"/>')
    cell._tc.get_or_add_tcPr().append(shading)


def set_table_borders(table, grid=True):
    tblPr = table._tbl.tblPr
    inner_v = f'<w:insideV w:val="single" w:sz="4" w:space="0" w:color="{HEX_BORDER}"/>' if grid else '<w:insideV w:val="none"/>'
    borders = parse_xml(f'''
        <w:tblBorders {nsdecls("w")}>
            <w:top w:val="single" w:sz="6" w:space="0" w:color="{HEX_BORDER}"/>
            <w:bottom w:val="single" w:sz="6" w:space="0" w:color="{HEX_BORDER}"/>
            <w:left w:val="single" w:sz="4" w:space="0" w:color="{HEX_BORDER}"/>
            <w:right w:val="single" w:sz="4" w:space="0" w:color="{HEX_BORDER}"/>
            <w:insideH w:val="single" w:sz="4" w:space="0" w:color="{HEX_BORDER}"/>
            {inner_v}
        </w:tblBorders>
    ''')
    tblPr.append(borders)


def add_header_footer(doc):
    for s in doc.sections:
        hp = s.header.paragraphs[0]
        hp.text = "Laporan Progres Proyek Besar FSD | Tahap Implementasi | AURA UII"
        hp.alignment = WD_ALIGN_PARAGRAPH.RIGHT
        for r in hp.runs:
            r.font.name = "Times New Roman"
            r.font.size = Pt(8.5)
            r.font.color.rgb = COLOR_MUTED

        fp = s.footer.paragraphs[0]
        fp.text = "Muhammad Nabil Hanif (23523270) | Informatika FTI UII | Fundamen Sains Data"
        fp.alignment = WD_ALIGN_PARAGRAPH.LEFT
        for r in fp.runs:
            r.font.name = "Times New Roman"
            r.font.size = Pt(8.5)
            r.font.color.rgb = COLOR_MUTED


def add_heading(doc, text, level=1):
    p = doc.add_paragraph()
    p.paragraph_format.keep_with_next = True
    r = p.add_run(text)
    r.font.name = "Times New Roman"
    r.bold = True
    r.font.color.rgb = COLOR_BLACK
    if level == 1:
        p.paragraph_format.space_before = Pt(14)
        p.paragraph_format.space_after = Pt(5)
        r.font.size = Pt(13)
    elif level == 2:
        p.paragraph_format.space_before = Pt(10)
        p.paragraph_format.space_after = Pt(3)
        r.font.size = Pt(11.5)
    else:
        p.paragraph_format.space_before = Pt(7)
        p.paragraph_format.space_after = Pt(2)
        r.font.size = Pt(11)
    p.alignment = WD_ALIGN_PARAGRAPH.LEFT
    return p


def add_p(doc, text, bold_prefix="", italic=False):
    p = doc.add_paragraph()
    p.alignment = WD_ALIGN_PARAGRAPH.JUSTIFY
    p.paragraph_format.line_spacing = 1.15
    p.paragraph_format.space_before = Pt(0)
    p.paragraph_format.space_after = Pt(4.5)
    if bold_prefix:
        rp = p.add_run(bold_prefix)
        rp.font.name = "Times New Roman"
        rp.font.size = Pt(11)
        rp.bold = True
        rp.font.color.rgb = COLOR_BLACK
    r = p.add_run(text)
    r.font.name = "Times New Roman"
    r.font.size = Pt(11)
    r.italic = italic
    r.font.color.rgb = COLOR_BLACK
    return p


def add_bullet(doc, text, bold_prefix=""):
    p = doc.add_paragraph(style="List Bullet")
    p.alignment = WD_ALIGN_PARAGRAPH.JUSTIFY
    p.paragraph_format.line_spacing = 1.15
    p.paragraph_format.space_before = Pt(0)
    p.paragraph_format.space_after = Pt(3.5)
    if bold_prefix:
        rp = p.add_run(bold_prefix)
        rp.font.name = "Times New Roman"
        rp.font.size = Pt(11)
        rp.bold = True
        rp.font.color.rgb = COLOR_BLACK
    r = p.add_run(text)
    r.font.name = "Times New Roman"
    r.font.size = Pt(11)
    r.font.color.rgb = COLOR_BLACK
    return p


def add_styled_table(doc, headers, rows, col_widths_cm, font_size=9.0, min_row_height_cm=None):
    tbl = doc.add_table(rows=1 + len(rows), cols=len(headers))
    tbl.alignment = WD_TABLE_ALIGNMENT.CENTER
    set_table_borders(tbl, grid=True)

    # Header row
    hdr_row = tbl.rows[0]
    trPr = hdr_row._tr.get_or_add_trPr()
    trPr.append(parse_xml(f'<w:tblHeader {nsdecls("w")}/>'))
    for j, h in enumerate(headers):
        cell = hdr_row.cells[j]
        cell.width = Cm(col_widths_cm[j])
        cell.vertical_alignment = WD_ALIGN_VERTICAL.CENTER
        set_cell_margins(cell, top=80, bottom=80, left=85, right=85)
        set_cell_shading(cell, HEX_HEADER)
        p = cell.paragraphs[0]
        p.alignment = WD_ALIGN_PARAGRAPH.CENTER
        p.paragraph_format.space_after = Pt(0)
        r = p.add_run(h)
        r.font.name = "Times New Roman"
        r.font.size = Pt(font_size)
        r.bold = True
        r.font.color.rgb = RGBColor(255, 255, 255)

    for i, row_data in enumerate(rows):
        row = tbl.rows[i + 1]
        if min_row_height_cm:
            row.height = Cm(min_row_height_cm)
        for j, val in enumerate(row_data):
            cell = row.cells[j]
            cell.width = Cm(col_widths_cm[j])
            cell.vertical_alignment = WD_ALIGN_VERTICAL.TOP
            set_cell_margins(cell, top=70, bottom=70, left=85, right=85)
            if i % 2 == 1:
                set_cell_shading(cell, HEX_ZEBRA)
            p = cell.paragraphs[0]
            p.alignment = WD_ALIGN_PARAGRAPH.LEFT
            p.paragraph_format.space_after = Pt(0)
            p.paragraph_format.line_spacing = 1.1
            r = p.add_run(val)
            r.font.name = "Times New Roman"
            r.font.size = Pt(font_size)
            if j == 0 and val.strip():
                r.bold = True
            r.font.color.rgb = COLOR_BLACK

    sp = doc.add_paragraph()
    sp.paragraph_format.space_before = Pt(0)
    sp.paragraph_format.space_after = Pt(4)
    return tbl


def add_callout(doc, title, text):
    tbl = doc.add_table(rows=1, cols=1)
    tbl.alignment = WD_TABLE_ALIGNMENT.CENTER
    cell = tbl.cell(0, 0)
    cell.width = Cm(16.0)
    set_cell_margins(cell, top=100, bottom=100, left=160, right=140)
    set_cell_shading(cell, HEX_CALLOUT_BG)
    tcPr = cell._tc.get_or_add_tcPr()
    tcPr.append(parse_xml(f'''
        <w:tcBorders {nsdecls("w")}>
            <w:top w:val="none"/>
            <w:left w:val="single" w:sz="24" w:space="0" w:color="{HEX_CALLOUT_BORDER}"/>
            <w:bottom w:val="none"/>
            <w:right w:val="none"/>
        </w:tcBorders>
    '''))
    p = cell.paragraphs[0]
    p.alignment = WD_ALIGN_PARAGRAPH.JUSTIFY
    p.paragraph_format.line_spacing = 1.15
    p.paragraph_format.space_after = Pt(0)
    rt = p.add_run(title + "\n")
    rt.font.name = "Times New Roman"
    rt.font.size = Pt(10.5)
    rt.bold = True
    rt.font.color.rgb = COLOR_ACCENT
    rb = p.add_run(text)
    rb.font.name = "Times New Roman"
    rb.font.size = Pt(10.5)
    rb.font.color.rgb = COLOR_BLACK

    sp = doc.add_paragraph()
    sp.paragraph_format.space_after = Pt(3)


def build_report():
    doc = Document()
    sec = doc.sections[0]
    sec.page_width = Cm(21.0)
    sec.page_height = Cm(29.7)
    sec.top_margin = Cm(2.5)
    sec.bottom_margin = Cm(2.5)
    sec.left_margin = Cm(2.5)
    sec.right_margin = Cm(2.5)

    normal = doc.styles["Normal"]
    normal.font.name = "Times New Roman"
    normal.font.size = Pt(11)
    normal.font.color.rgb = COLOR_BLACK
    normal.paragraph_format.alignment = WD_ALIGN_PARAGRAPH.JUSTIFY
    normal.paragraph_format.line_spacing = 1.15

    add_header_footer(doc)

    # Title Block
    pt = doc.add_paragraph()
    pt.alignment = WD_ALIGN_PARAGRAPH.CENTER
    pt.paragraph_format.space_after = Pt(2)
    rt = pt.add_run("LAPORAN PROGRES PROYEK BESAR TAHAP IMPLEMENTASI\nMATA KULIAH FUNDAMEN SAINS DATA (FSD)")
    rt.font.name = "Times New Roman"
    rt.font.size = Pt(14.5)
    rt.bold = True
    rt.font.color.rgb = COLOR_BLACK

    ps = doc.add_paragraph()
    ps.alignment = WD_ALIGN_PARAGRAPH.CENTER
    ps.paragraph_format.space_after = Pt(10)
    rs = ps.add_run("AURA UII: Asisten Regulasi Akademik Two-Stage RAG, Prediksi Risiko Studi Berbasis Machine Learning, dan Integrasi Mobile-Web")
    rs.font.name = "Times New Roman"
    rs.font.size = Pt(11)
    rs.italic = True
    rs.font.color.rgb = COLOR_MUTED

    # Metadata & Mandatory 3 Links
    add_styled_table(
        doc,
        headers=["Atribut Identitas & Deliverables", "Keterangan"],
        rows=[
            ("Nama Mahasiswa / NIM", "Muhammad Nabil Hanif / 23523270"),
            ("Program Studi / Fakultas", "Informatika / Fakultas Teknologi Industri, Universitas Islam Indonesia"),
            ("Judul Proyek Awal", "AURA UII (Asisten Virtual Akademik Cerdas UII Berbasis Two-Stage RAG dan Virtual DPA)"),
            ("Nama Produk", "AURA UII (Academic Universal Regulatory Assistant)"),
            ("Kode SIRKEL", "Non-SIRKEL (Judul Usulan Mandiri / Lanjutan Proyek Sebelumnya)"),
            ("Link Aplikasi Mobile (APK)", APK_URL),
            ("Link Aplikasi Web (Deployment)", WEB_URL),
            ("Link Repository GitHub", REPO_URL),
        ],
        col_widths_cm=[5.3, 10.7],
        font_size=9.5,
    )

    # ==========================================================
    # BAGIAN 1: TAHAP AWAL - PROJECT REFINEMENT (BEFORE VS AFTER)
    # ==========================================================
    add_heading(doc, "1. Tahap Awal: Project Refinement (Before vs. After)", level=1)

    add_heading(doc, "1.1 Peninjauan Ulang Masalah, Target Pengguna, Kompetitor, dan Nilai Tambah", level=2)
    add_p(
        doc,
        "Pada penugasan eksplorasi produk sebelumnya, AURA UII difokuskan sebagai asisten tanya jawab regulasi akademik UII berbasis web yang memanfaatkan Two-Stage Retrieval-Augmented Generation (RAG) dan pengecekan berkas KHS/KRS. Pada tahap implementasi lanjutan Fundamen Sains Data ini, ruang lingkup produk disempurnakan agar tidak hanya reaktif menjawab pertanyaan pasal, tetapi juga proaktif memprediksi risiko masa studi mahasiswa menggunakan algoritma Machine Learning klasik serta mudah diakses secara lintas perangkat melalui ekosistem Mobile Android dan Web yang saling melengkapi.",
    )
    add_bullet(doc, "Mahasiswa sering terlambat mendaftar seminar proposal atau terkena evaluasi masa studi (semester 4 dan 8) akibat kesenjangan pemahaman terhadap buku pedoman yang tebal, salah hitung SKS, dan tidak adanya alat prediksi dini kelulusan maupun akses konsultasi cepat via ponsel.", "Masalah Utama: ")
    add_bullet(doc, "Mahasiswa S1 Informatika FTI UII (pengguna primer untuk konsultasi regulasi, cek KHS, dan simulasi risiko studi), serta Dosen Pembimbing Akademik / Admin Prodi (pengguna sekunder untuk pembaruan korpus regulasi resmi).", "Target Pengguna: ")
    add_bullet(doc, "ChatGPT/LLM generik (rentan halusinasi pasal karena tidak tertambat pada pedoman resmi UII), pencarian kata kunci manual pada dokumen PDF (gagal menangani kesenjangan istilah formal vs percakapan), dan loket administrasi prodi (terbatas jam kerja dan antrean fisik).", "Kompetitor & Alternatif Eksisting: ")
    add_callout(
        doc,
        "Rumusan Ulang Value Proposition AURA UII:",
        "AURA UII adalah ekosistem konsultasi regulasi akademik Mobile-Web pertama bagi mahasiswa Informatika FTI UII yang menggabungkan jawaban AI anti-halusinasi bersitasi pasal resmi (Two-Stage RAG), evaluasi KHS nol-penyimpanan di memori (Zero Persistence Privacy), serta prediksi risiko keterlambatan studi dan estimasi semester lulus berbasis Machine Learning klasik (KNN, Multiple Linear Regression, dan Multinomial Naive Bayes) yang tersinkronisasi otomatis melalui satu akun Google.",
    )

    add_heading(doc, "1.2 Keputusan Fitur: Dipertahankan, Diperbaiki, Ditambahkan, dan Tidak Dilanjutkan", level=2)
    add_bullet(doc, "Pipeline Two-Stage Neural RAG Pure Go (Cohere Embed v3 -> Pinecone Top-20 -> Cohere Rerank v3.5 Top-8 -> DeepSeek-V3), sitasi pasal wajib, direktori 41 dosen & 7 kluster riset Informatika UII, serta pemrosesan KHS in-memory Zero Persistence.", "Fitur Dipertahankan: ")
    add_bullet(doc, "Keamanan endpoint admin (/api/ingest & upload regulasi) diperketat menggunakan verifikasi fail-closed X-Admin-Key dengan constant-time comparison, validasi ekstensi berkas ketat (.pdf, .txt, .csv, .md), serta perluasan skema sinkronisasi lintas perangkat di Supabase.", "Fitur Diperbaiki: ")
    add_bullet(doc, "(1) Modul Machine Learning klasik Pure Go (Multinomial Naive Bayes klasifikasi 5 kluster topik regulasi, KNN k=5 prediksi risiko studi, dan Multiple Linear Regression estimasi semester lulus) beserta antarmuka Web ML Studio (/ml); (2) Aplikasi Mobile Android Native (Kotlin + Material 3, APK siap instal) dengan 4 tab fungsional yang saling melengkapi dengan Web melalui Supabase & Google OAuth.", "Fitur Ditambahkan: ")
    add_bullet(doc, "Integrasi tulis langsung (write access) ke SIA UII tetap tidak dibuat (Won't Have) demi menjaga keamanan data akademik induk kampus; bot Telegram tidak dilanjutkan dan digantikan oleh Aplikasi Mobile Android native agar mendukung Google Login, upload KHS lokal, dan sinkronisasi penuh dengan Web.", "Fitur Dihapus / Tidak Dilanjutkan: ")

    add_heading(doc, "1.3 Tabel Tindak Lanjut Evaluasi Tiga Peer Reviewer", level=2)
    add_p(
        doc,
        "Tabel berikut disiapkan untuk mencatat masukan dari tiga peer reviewer beserta keputusan tindak lanjut dan status implementasinya. Catatan: karena mahasiswa belum memperoleh catatan tertulis dari tiga peer reviewer pada sesi kelas sebelumnya, baris masukan reviewer dibiarkan kosong secara jujur untuk dilengkapi kemudian tanpa rekayasa data.",
    )
    add_styled_table(
        doc,
        headers=["Nama Reviewer", "Masukan", "Keputusan dan Alasan", "Perubahan yang Dilakukan", "Bukti / Status Implementasi"],
        rows=[
            ("Reviewer 1:\n(Belum diisi)", "", "", "", ""),
            ("Reviewer 2:\n(Belum diisi)", "", "", "", ""),
            ("Reviewer 3:\n(Belum diisi)", "", "", "", ""),
        ],
        col_widths_cm=[2.8, 3.3, 3.3, 3.3, 3.3],
        font_size=8.8,
        min_row_height_cm=1.5,
    )

    add_heading(doc, "1.4 Tabel Perbandingan Before vs. After", level=2)
    add_styled_table(
        doc,
        headers=["Aspek", "Before (Proyek Awal)", "After (Penyempurnaan Implementasi)", "Status & Alasan"],
        rows=[
            (
                "Masalah",
                "Fokus pada kebingungan mahasiswa memahami pasal regulasi dan cek manual syarat SKS/KHS.",
                "Diperluas mencakup kebutuhan deteksi dini risiko keterlambatan studi/DO, klasifikasi otomatis topik pertanyaan, dan akses konsultasi cepat di ponsel.",
                "Sudah Diimplementasikan. Menjawab kebutuhan analitik prediktif dan mobilitas mahasiswa.",
            ),
            (
                "Target Pengguna",
                "Mahasiswa Informatika FTI UII (konsultasi) dan admin prodi (upload dokumen).",
                "Tetap: Mahasiswa S1 Informatika FTI UII (primer) dan DPA/Admin Prodi (sekunder).",
                "Tidak Berubah. Alasan: segmen pengguna sudah spesifik, tervalidasi pada korpus FTI UII.",
            ),
            (
                "Fitur",
                "Web Chat RAG, FAQ regulasi, upload KHS in-memory, login Google web.",
                "Ditambah Web ML Studio (/ml), API ML (/api/ml/predict, /classify, /metrics), dan Aplikasi Mobile Android native 4 tab (Chat AI, Prediksi ML, Cek KHS, Akun & Sync).",
                "Sudah Diimplementasikan di source code & APK CI. Rencana lanjutan: ekspor PDF riwayat konsultasi.",
            ),
            (
                "Keunggulan Produk",
                "Jawaban anti-halusinasi bersitasi pasal resmi (UII-Bench-50 RTS 0.9055) dan Zero Persistence KHS.",
                "Ditambah analitik prediktif risiko studi (KNN + Regresi Linear) + klasifikasi topik Naive Bayes + akses lintas perangkat Mobile-Web tersinkronisasi.",
                "Sudah Diimplementasikan. Memberikan nilai tambah ganda: konsultatif (RAG) dan prediktif (ML).",
            ),
            (
                "Integrasi Mobile-Web",
                "Hanya aplikasi Web (aura.imuii.id); belum ada aplikasi mobile terinstal.",
                "Aplikasi Android Native (Kotlin, APK) dan Web berbagi Supabase Auth, chat_sessions, chat_messages, ml_predictions, serta API AURA Core.",
                "Sudah Diimplementasikan (kode + build APK + migrasi SQL). Rencana: sinkronisasi live migrasi tabel ml_predictions di server produksi.",
            ),
            (
                "Pemanfaatan Data",
                "Korpus PDF regulasi UII diindeks ke Pinecone dan riwayat chat disimpan di Supabase.",
                "Dataset nyata UII-Bench-50 + Study-Cases-15 (65 skenario) dimanfaatkan melatih Naive Bayes; 180 profil akademik berbasis aturan UII melatih KNN & Regresi Linear; log prediksi disimpan di Supabase.",
                "Sudah Diimplementasikan dan terverifikasi lewat unit test & 5-fold Cross-Validation.",
            ),
            (
                "Machine Learning",
                "Belum memiliki algoritma ML klasik (hanya pipeline AI API / RAG).",
                "3 algoritma ML klasik murni Go (+ fallback Kotlin on-device): Multinomial Naive Bayes, Standardized KNN (k=5), dan OLS Multiple Linear Regression.",
                "Sudah Diimplementasikan dengan metrik CV tinggi (NB 93.85%, KNN 98.89%, R2 0.9642).",
            ),
            (
                "AI API",
                "Cohere Embed v3, Pinecone ANN, Cohere Rerank v3.5, Jina Reader, DeepSeek-V3.",
                "Dipertahankan penuh dan diperkaya integrasi pemanggilan langsung dari Aplikasi Mobile Android (/api/chat dan /api/upload).",
                "Sudah Diimplementasikan. Alasan dipertahankan: performa akurasi terbukti unggul pada benchmark.",
            ),
            (
                "Manfaat bagi Pengguna",
                "Mahasiswa memperoleh kepastian aturan akademik 24/7 lewat browser.",
                "Mahasiswa dapat berkonsultasi via ponsel, memantau risiko keterlambatan studi sejak dini, dan melanjutkan riwayat yang sama di layar Web secara mulus.",
                "Sudah Diimplementasikan pada alur end-to-end Mobile <-> Supabase <-> Web.",
            ),
        ],
        col_widths_cm=[2.4, 4.1, 5.2, 4.3],
        font_size=8.6,
    )

    # ==========================================================
    # BAGIAN 2: PROGRES PERSYARATAN TEKNIS WAJIB
    # ==========================================================
    add_heading(doc, "2. Progres Implementasi Persyaratan Teknis Wajib", level=1)

    add_heading(doc, "2.1 Integrasi Mobile-Web dan Alur Penggunaan End-to-End", level=2)
    add_p(
        doc,
        "Aplikasi Mobile Android (aura-core/mobile/, dibangun dengan Kotlin + Material 3 + OkHttp + Chrome Custom Tabs) dan Aplikasi Web (aura-core/web/, disajikan oleh server Go) dirancang saling melengkapi dengan pembagian peran yang jelas:",
    )
    add_bullet(doc, "Dioptimalkan untuk mobilitas mahasiswa (on-the-go): login akun Google via Chrome Custom Tabs, konsultasi cepat regulasi UII disertai label topik otomatis Naive Bayes, pemilihan berkas KHS/Transkrip lokal (PDF/TXT/CSV), dan simulasi instan Prediksi Risiko Studi (KNN + Regresi Linear) yang tetap dapat berjalan meskipun offline lewat engine Kotlin on-device.", "Peran Aplikasi Mobile (APK): ")
    add_bullet(doc, "Dioptimalkan untuk analisis mendalam di layar lebar: Workspace Chat streaming SSE (Server-Sent Events), AURA ML Studio (/ml) yang menampilkan tabel 5 tetangga terdekat KNN, grafik probabilitas 5 kluster Naive Bayes, dashboard evaluasi 5-Fold Cross-Validation, katalog FAQ regulasi, serta unggah dokumen regulasi resmi oleh admin.", "Peran Aplikasi Web: ")
    add_bullet(doc, "(1) Mahasiswa membuka AURA UII Mobile APK dan login menggunakan akun Google (Supabase OAuth); (2) Mahasiswa menjalankan Prediksi ML Risiko Studi atau mengirim pertanyaan regulasi di tab Chat AI; (3) Hasil prediksi otomatis tersimpan ke tabel public.ml_predictions (source_platform='mobile') dan riwayat percakapan ke public.chat_sessions & public.chat_messages di Supabase; (4) Mahasiswa membuka Web App (/chat atau /ml) dengan akun Google yang sama dan langsung melihat riwayat chat serta hasil prediksi berlabel [MOBILE] tersinkronisasi secara real-time.", "Alur Penggunaan End-to-End: ")

    add_heading(doc, "2.2 Integrasi Supabase, Google Login, dan Pengaturan Hak Akses", level=2)
    add_p(
        doc,
        "Kedua platform terhubung ke satu proyek Supabase yang sama (https://fwvywtrtrykphttthaib.supabase.co) dengan isolasi data ketat berbasis PostgreSQL Row-Level Security (RLS):",
    )
    add_bullet(doc, "Pada Web menggunakan Supabase JS SDK v2 (/login dan /auth/callback). Pada Mobile Android menggunakan Chrome Custom Tabs mengarah ke endpoint Supabase GoTrue OAuth dengan deep link callback aurauii://auth/callback (mencegah pemblokiran disallowed_useragent Google pada WebView) disertai opsi fallback Login Email/Password.", "Google Login Lintas Platform: ")
    add_bullet(doc, "Tabel public.chat_sessions, public.chat_messages (migrations/001_initial_schema.sql), dan public.ml_predictions (migrations/002_ml_predictions.sql) menerapkan kebijakan RLS auth.uid() = user_id untuk SELECT, INSERT, UPDATE, dan DELETE sehingga setiap mahasiswa hanya dapat mengakses data miliknya sendiri.", "Hak Akses Mahasiswa (RLS): ")
    add_bullet(doc, "Endpoint administratif /api/ingest dan unggah regulasi (/api/upload?type=regulation) dilindungi oleh autentikasi X-Admin-Key berbasis subtle.ConstantTimeCompare yang bersifat fail-closed (menolak semua akses apabila kunci admin belum dikonfigurasi), serta kebijakan tabel public.documents membatasi modifikasi hanya untuk service_role.", "Hak Akses Admin & Keamanan: ")

    add_heading(doc, "2.3 Integrasi AI API (Two-Stage Neural RAG)", level=2)
    add_p(
        doc,
        "AURA Core mengorkestrasi beberapa AI API secara native dalam bahasa Go tanpa ketergantungan framework eksternal: Cohere Embeddings Multilingual v3.0 (vektor 1024 dimensi), Pinecone Serverless Vector Database (pencarian ANN Top-20), Cohere Cross-Encoder Rerank v3.5 (penyortiran ulang presisi Top-8), Jina Reader API (ekstraksi PDF regulasi ke Markdown), serta DeepSeek-V3 (generasi jawaban anti-halusinasi bersitasi pasal dengan temperatur 0.2). Evaluasi empiris pada 50 skenario UII-Bench-50 membuktikan arsitektur Two-Stage RAG mencapai skor komposit Mean RTS 0.9055 (Context Relevance 0.8740, Groundedness 0.9180, Answer Relevance 0.9860), mengungguli baseline Single-Stage tanpa reranker (Mean RTS 0.8617, Groundedness 0.8122).",
    )

    add_heading(doc, "2.4 Implementasi Machine Learning Klasik dan Evaluasi Model", level=2)
    add_p(
        doc,
        "Untuk memenuhi persyaratan wajib Machine Learning di luar pemanggilan AI API, telah diimplementasikan tiga algoritma Machine Learning klasik dari nol (Pure Go pada aura-core/internal/ml/ serta mirror Kotlin pada aura-core/mobile/app/src/main/java/id/imuii/aura/MlEngine.kt). Seluruh model diuji otomatis melalui unit test (go test -v ./internal/ml/...) menggunakan skema 5-Fold Stratified Cross-Validation:",
    )

    add_styled_table(
        doc,
        headers=["Model & Algoritma ML", "Tugas & Fitur Input", "Dataset Latih", "Hasil Evaluasi 5-Fold CV"],
        rows=[
            (
                "1. Multinomial Naive Bayes\n(Laplace Smoothing alpha=1.0, Unigram + Bigram)",
                "Klasifikasi otomatis pertanyaan mahasiswa ke 5 kluster regulasi akademik UII (Sempro, Beban SKS, SK Pembimbing, Turnitin, Yudisium).",
                "65 skenario berlabel nyata dari UII-Bench-50 & Study-Cases-15 (634 fitur vocab setelah stopword filtering Bahasa Indonesia).",
                "Accuracy: 93.85%\nMacro Precision: 94.18%\nMacro Recall: 93.85%\nMacro F1-Score: 93.83%",
            ),
            (
                "2. K-Nearest Neighbors (KNN)\n(k=5, Z-Score Standardized Euclidean, Distance-Weighted)",
                "Klasifikasi tingkat risiko studi mahasiswa ke 3 kelas: Lulus Tepat Waktu (Aman), Perlu Pendampingan DPA (Waspada), Berisiko Evaluasi/DO (Kritis). Fitur: Semester, SKS Lulus, IPK, IPS Terakhir, Nilai D, Nilai E, Lulus Metopen.",
                "180 profil akademik mahasiswa yang dibangkitkan secara deterministik (seed NIM 23523270) berdasarkan ambang resmi Pedoman Akademik UII.",
                "Accuracy: 98.89%\nMacro F1-Score: 98.89%\n(5-Fold Stratified CV)",
            ),
            (
                "3. Multiple Linear Regression\n(OLS Normal Equation dengan L2 Ridge 1e-4)",
                "Prediksi variabel kontinu Estimasi Total Semester Kelulusan (target semester 7.0 - 15.0) dari 7 fitur akademik terstandardisasi.",
                "180 profil akademik mahasiswa yang sama dengan model KNN.",
                "R-Squared (R2): 0.9642\nRMSE: 0.5671 semester\nMAE: 0.4367 semester",
            ),
        ],
        col_widths_cm=[3.6, 4.6, 4.0, 3.8],
        font_size=8.6,
    )

    add_p(
        doc,
        "Ketiga model tersebut terekspos melalui endpoint REST /api/ml/classify (Naive Bayes), /api/ml/predict (KNN + Linear Regression + cross-check aturan SKS & Sempro UII), dan /api/ml/metrics (ringkasan metrik CV), serta dapat dioperasikan langsung oleh pengguna melalui Web ML Studio (/ml) maupun tab Prediksi ML pada Aplikasi Mobile Android.",
    )

    # ==========================================================
    # BAGIAN 3: STATUS IMPLEMENTASI & FITUR BELUM SELESAI
    # ==========================================================
    add_heading(doc, "3. Ringkasan Status Fitur (Selesai vs. Belum Selesai)", level=1)
    add_styled_table(
        doc,
        headers=["Komponen / Fitur", "Status", "Bukti Implementasi / Catatan"],
        rows=[
            ("Backend Pure Go Two-Stage RAG & API (/api/chat, /stream, /upload)", "Selesai", "Teruji lewat go test ./... (seluruh paket PASS) di repository IMUII-Go."),
            ("Algoritma ML Klasik (Naive Bayes, KNN k=5, Multiple Linear Regression)", "Selesai", "aura-core/internal/ml/ (CV Acc 93.85%, 98.89%, R2 0.9642) & endpoint /api/ml/*."),
            ("Web ML Studio (/ml) + Integrasi Navigasi Web", "Selesai", "aura-core/web/templates/ml.html terhubung ke /api/ml/* & Supabase."),
            ("Aplikasi Mobile Android Native (Kotlin, 4 Tab + On-Device ML)", "Selesai", "aura-core/mobile/ + GitHub Actions CI menghasilkan AURA-UII-Mobile.apk."),
            ("Skema Supabase RLS & Google Login Web/Mobile", "Selesai (Kode)", "migrations/001_initial_schema.sql & 002_ml_predictions.sql + Chrome Custom Tabs."),
            ("Eksekusi SQL 002_ml_predictions.sql & Redirect URI aurauii:// di Dashboard Supabase", "Belum Selesai (Konfigurasi Live)", "Skrip migrasi siap dijalankan di SQL Editor Supabase; redirect URI perlu didaftarkan pada Auth Settings Supabase agar Google Login Mobile redirect otomatis."),
            ("Deploy Update Fitur /ml ke Server Produksi Web & Pengisian 3 Peer Reviewer", "Belum Selesai", "Perlu git pull & rebuild di server produksi untuk mengaktifkan halaman /ml secara publik; tabel 3 peer reviewer menunggu catatan review kelas."),
        ],
        col_widths_cm=[5.4, 3.0, 7.6],
        font_size=8.8,
    )

    # ==========================================================
    # BAGIAN 4: DELIVERABLES & PETUNJUK SINGKAT MENJALANKAN
    # ==========================================================
    add_heading(doc, "4. Deliverables Tautan Resmi dan Petunjuk Singkat Menjalankan", level=1)
    add_bullet(doc, APK_URL, "Link Aplikasi Mobile (APK Siap Instal Android): ")
    add_bullet(doc, WEB_URL, "Link Aplikasi Web (Deployment): ")
    add_bullet(doc, REPO_URL, "Link Repository GitHub (Source Code Web, Backend Go, ML & Mobile): ")

    add_heading(doc, "Petunjuk Singkat Menjalankan Aplikasi dari Source Code", level=2)
    add_bullet(doc, "Clone repository https://github.com/848ill/IMUII-Go, masuk ke folder aura-core, salin .env.example menjadi .env lalu lengkapi API key (DeepSeek, Cohere, Pinecone, Jina, Supabase). Jalankan 'go run cmd/server/main.go' kemudian buka http://localhost:8090 (Chat: /chat, ML Studio: /ml). Pengujian otomatis ML & API: jalankan 'go test -v ./...' di folder aura-core.", "Menjalankan Web & Backend Go + ML: ")
    add_bullet(doc, "Unduh langsung berkas AURA-UII-Mobile.apk dari tautan GitHub Releases di atas dan instal pada perangkat Android (minimal Android 8.0 / API 26), atau build mandiri melalui Android Studio / Gradle 8.7 pada direktori aura-core/mobile dengan perintah 'gradle assembleDebug'.", "Menjalankan Aplikasi Mobile Android: ")

    doc.save(OUTPUT_DOCX)
    print(f"[OK] DOCX generated: {OUTPUT_DOCX}")

    if os.path.isdir(GDRIVE_DIR):
        shutil.copy2(OUTPUT_DOCX, os.path.join(GDRIVE_DIR, os.path.basename(OUTPUT_DOCX)))
        print(f"[OK] Copied to Google Drive: {GDRIVE_DIR}")


if __name__ == "__main__":
    build_report()
