-- Migration: 003_long_term_storage.sql
-- Purpose: Create schema for long-term storage of Redis/Telemetry data in Postgres

-- Enable UUID extension for unique record identifiers
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Create table for long-term metric storage
-- This mirrors the structure of data flowing through Redis Streams
CREATE TABLE IF NOT EXISTS metric_archives (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    -- Tenant/Service Identifiers
    organization_id INTEGER NOT NULL,
    service_name VARCHAR(255) NOT NULL,
    environment VARCHAR(50) NOT NULL,
    
    -- HTTP/Request Details
    http_method VARCHAR(10) NOT NULL,
    http_route TEXT NOT NULL,
    http_status_code INTEGER NOT NULL,
    
    -- Performance Metrics
    latency_ms DOUBLE PRECISION NOT NULL,
    
    -- Error Tracking
    is_error BOOLEAN DEFAULT FALSE,
    error_class VARCHAR(255),
    
    -- Timestamps
    event_timestamp TIMESTAMP WITH TIME ZONE NOT NULL,
    archived_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,

    -- Indexes for common query patterns
    CONSTRAINT fk_organization
        FOREIGN KEY(organization_id) 
        REFERENCES organizations(id)
);

-- Indexes for optimize lookups and time-range queries
CREATE INDEX IF NOT EXISTS idx_archives_org_time ON metric_archives(organization_id, event_timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_archives_service ON metric_archives(service_name);
CREATE INDEX IF NOT EXISTS idx_archives_error ON metric_archives(is_error) WHERE is_error = TRUE;
