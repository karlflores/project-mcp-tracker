DROP TRIGGER IF EXISTS trg_notify_backlog_items ON backlog_items;
DROP TRIGGER IF EXISTS trg_notify_tasks ON tasks;
DROP TRIGGER IF EXISTS trg_notify_features ON features;
DROP TRIGGER IF EXISTS trg_notify_epics ON epics;
DROP TRIGGER IF EXISTS trg_notify_projects ON projects;
DROP FUNCTION IF EXISTS notify_tracker_event();
