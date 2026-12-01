ALTER TABLE public.recruitment_periods
  ADD COLUMN recruitment_type text,
  ADD CONSTRAINT recruitment_periods_recruitment_type_check
    CHECK (recruitment_type IN ('host', 'ot', 'pg'));
