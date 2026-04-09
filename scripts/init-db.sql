-- Initialize Baimir database
-- This script runs when PostgreSQL container starts for the first time

-- Create extensions
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Create enum types
CREATE TYPE user_role AS ENUM ('customer', 'engineer', 'admin');
CREATE TYPE request_status AS ENUM ('pending', 'active', 'completed', 'cancelled', 'rejected');
CREATE TYPE offer_status AS ENUM ('pending', 'accepted', 'rejected', 'counter_offered', 'withdrawn');
CREATE TYPE repair_result AS ENUM ('success', 'fail');

-- Create indexes will be handled by migrations
-- This file is just for basic setup
