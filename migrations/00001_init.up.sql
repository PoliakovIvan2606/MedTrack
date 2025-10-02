BEGIN;

SET statement_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = ON;
SET check_function_bodies = FALSE;
SET client_min_messages = WARNING;
SET search_path = public, extensions;
SET default_tablespace = '';
SET default_with_oids = FALSE;



-- TABLES --
CREATE TABLE public.patients (
    id SERIAL PRIMARY KEY,
    first_name  VARCHAR(100) NOT NULL,
    last_name   VARCHAR(100) NOT NULL,
    middle_name VARCHAR(100),
    birthday    DATE NOT NULL,
    gender      VARCHAR(10) CHECK (gender IN ('male', 'female')) NOT NULL,
    height      INT NOT NULL, -- в см
    weight      INT NOT NULL, -- в кг
    created_at  TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE public.doctors (
    id SERIAL PRIMARY KEY,
    first_name  VARCHAR(100) NOT NULL,
    last_name   VARCHAR(100) NOT NULL,
    middle_name VARCHAR(100)
);

CREATE TABLE public.doctor_patients (
    doctor_id INT NOT NULL,
    patient_id INT NOT NULL,
    PRIMARY KEY (doctor_id, patient_id),
    FOREIGN KEY (doctor_id) REFERENCES doctors(id) ON DELETE CASCADE,
    FOREIGN KEY (patient_id) REFERENCES patients(id) ON DELETE CASCADE
);

-- DATA -- 

INSERT INTO public.patients (
    first_name,
    last_name,
    middle_name,
    birthday,
    gender,
    height,
    weight
) VALUES (
    'Ivan',
    'Poliakov',
    'Sergeevich',
    '2005-06-26',
    'male',
    173,
    67
);

INSERT INTO public.doctors (
    first_name,
    last_name,
    middle_name
) VALUES (
    'Ivan',
    'Poliakov',
    'Sergeevich'
);

COMMIT;