ALTER TABLE student_interaction_events
  DROP CHECK student_interaction_events_chk_1,
  DROP CHECK student_interaction_events_chk_2,
  ADD CONSTRAINT student_interaction_events_type_check
    CHECK (event_type IN ('profile_saved','positioning_generated','volunteer_plan_saved','volunteer_simulation_action','information_search_completed')),
  ADD CONSTRAINT student_interaction_events_payload_check CHECK (
    (event_type='information_search_completed' AND record_id IS NULL AND version_no IS NULL AND result_count IS NOT NULL AND result_count BETWEEN 0 AND 20 AND idempotency_key IS NOT NULL AND request_hash IS NOT NULL)
    OR
    (event_type IN ('profile_saved','positioning_generated','volunteer_plan_saved','volunteer_simulation_action') AND record_id IS NOT NULL AND version_no IS NOT NULL AND version_no > 0 AND result_count IS NULL AND idempotency_key IS NULL AND request_hash IS NULL)
  );
