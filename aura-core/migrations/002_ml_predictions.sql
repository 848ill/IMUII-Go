-- ====================================================================
-- AURA Core: Machine Learning Predictions & Mobile-Web Sync Migration
-- Migration: 002_ml_predictions.sql
-- Description: Creates ml_predictions table with Row-Level Security (RLS)
--              so Mobile APK and Web App share student ML predictions in real time.
-- ====================================================================

CREATE TABLE IF NOT EXISTS public.ml_predictions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES auth.users(id) ON DELETE CASCADE,
    source_platform TEXT NOT NULL DEFAULT 'web' CHECK (source_platform IN ('web', 'mobile')),
    semester INT NOT NULL CHECK (semester BETWEEN 1 AND 14),
    sks_lulus INT NOT NULL CHECK (sks_lulus BETWEEN 0 AND 200),
    ipk NUMERIC(3,2) NOT NULL CHECK (ipk BETWEEN 0.00 AND 4.00),
    ips_terakhir NUMERIC(3,2) NOT NULL CHECK (ips_terakhir BETWEEN 0.00 AND 4.00),
    jumlah_nilai_d INT NOT NULL DEFAULT 0,
    jumlah_nilai_e INT NOT NULL DEFAULT 0,
    lulus_metopen BOOLEAN NOT NULL DEFAULT false,
    risk_class INT NOT NULL CHECK (risk_class IN (0, 1, 2)),
    risk_label TEXT NOT NULL,
    confidence NUMERIC(5,4) NOT NULL,
    predicted_grad_semester NUMERIC(4,2) NOT NULL,
    max_sks_next INT NOT NULL,
    eligible_sempro BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT timezone('utc'::text, now())
);

CREATE INDEX IF NOT EXISTS idx_ml_predictions_user_created
    ON public.ml_predictions(user_id, created_at DESC);

ALTER TABLE public.ml_predictions ENABLE ROW LEVEL SECURITY;

CREATE POLICY "Users can select own ml predictions"
    ON public.ml_predictions FOR SELECT
    USING (auth.uid() = user_id);

CREATE POLICY "Users can insert own ml predictions"
    ON public.ml_predictions FOR INSERT
    WITH CHECK (auth.uid() = user_id);

CREATE POLICY "Users can delete own ml predictions"
    ON public.ml_predictions FOR DELETE
    USING (auth.uid() = user_id);
