CREATE OR REPLACE FUNCTION notify_tracker_event() RETURNS TRIGGER AS $$
DECLARE
    project_id_val UUID;
    record_id UUID;
BEGIN
    IF (TG_OP = 'DELETE') THEN
        record_id := OLD.id;
    ELSE
        record_id := NEW.id;
    END IF;

    -- Resolve project_id based on table
    CASE TG_TABLE_NAME
        WHEN 'projects' THEN
            project_id_val := record_id;
        WHEN 'epics' THEN
            IF (TG_OP = 'DELETE') THEN
                project_id_val := OLD.project_id;
            ELSE
                project_id_val := NEW.project_id;
            END IF;
        WHEN 'features' THEN
            IF (TG_OP = 'DELETE') THEN
                project_id_val := OLD.project_id;
            ELSE
                project_id_val := NEW.project_id;
            END IF;
        WHEN 'tasks' THEN
            SELECT f.project_id INTO project_id_val
            FROM features f
            WHERE f.id = COALESCE(NEW.feature_id, OLD.feature_id);
        WHEN 'backlog_items' THEN
            IF (TG_OP = 'DELETE') THEN
                project_id_val := OLD.project_id;
            ELSE
                project_id_val := NEW.project_id;
            END IF;
        ELSE
            project_id_val := NULL;
    END CASE;

    PERFORM pg_notify(
        'tracker_events',
        json_build_object(
            'table',      TG_TABLE_NAME,
            'action',     lower(TG_OP),
            'id',         record_id,
            'project_id', project_id_val
        )::text
    );

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_notify_projects
    AFTER INSERT OR UPDATE OR DELETE ON projects
    FOR EACH ROW EXECUTE FUNCTION notify_tracker_event();

CREATE TRIGGER trg_notify_epics
    AFTER INSERT OR UPDATE OR DELETE ON epics
    FOR EACH ROW EXECUTE FUNCTION notify_tracker_event();

CREATE TRIGGER trg_notify_features
    AFTER INSERT OR UPDATE OR DELETE ON features
    FOR EACH ROW EXECUTE FUNCTION notify_tracker_event();

CREATE TRIGGER trg_notify_tasks
    AFTER INSERT OR UPDATE OR DELETE ON tasks
    FOR EACH ROW EXECUTE FUNCTION notify_tracker_event();

CREATE TRIGGER trg_notify_backlog_items
    AFTER INSERT OR UPDATE OR DELETE ON backlog_items
    FOR EACH ROW EXECUTE FUNCTION notify_tracker_event();
