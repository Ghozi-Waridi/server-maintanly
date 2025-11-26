-- Maintainly Database Initialization Script
-- Generated from maintain.sql dump

SET SQL_MODE = "NO_AUTO_VALUE_ON_ZERO";
START TRANSACTION;
SET time_zone = "+00:00";

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!40101 SET NAMES utf8mb4 */;

-- --------------------------------------------------------
-- Struktur dari tabel `Users`
-- --------------------------------------------------------

CREATE TABLE IF NOT EXISTS `Users` (
  `user_id` bigint NOT NULL AUTO_INCREMENT,
  `full_name` varchar(255) NOT NULL,
  `email` varchar(255) NOT NULL,
  `password_hash` varchar(255) NOT NULL,
  `created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
  `reminder_preference_days` int DEFAULT '7',
  PRIMARY KEY (`user_id`),
  UNIQUE KEY `email` (`email`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- --------------------------------------------------------
-- Struktur dari tabel `Assets`
-- --------------------------------------------------------

CREATE TABLE IF NOT EXISTS `Assets` (
  `asset_id` bigint NOT NULL AUTO_INCREMENT,
  `user_id` bigint NOT NULL,
  `asset_name` varchar(255) NOT NULL,
  `category` varchar(100) DEFAULT NULL,
  `description` text,
  `purchase_date` date DEFAULT NULL,
  PRIMARY KEY (`asset_id`),
  KEY `user_id` (`user_id`),
  CONSTRAINT `Assets_ibfk_1` FOREIGN KEY (`user_id`) REFERENCES `Users` (`user_id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- --------------------------------------------------------
-- Struktur dari tabel `Service_Providers`
-- --------------------------------------------------------

CREATE TABLE IF NOT EXISTS `Service_Providers` (
  `provider_id` bigint NOT NULL AUTO_INCREMENT,
  `user_id` bigint NOT NULL,
  `provider_name` varchar(255) NOT NULL,
  `phone_number` varchar(50) DEFAULT NULL,
  `address` text,
  `category` varchar(100) DEFAULT NULL,
  PRIMARY KEY (`provider_id`),
  KEY `user_id` (`user_id`),
  CONSTRAINT `Service_Providers_ibfk_1` FOREIGN KEY (`user_id`) REFERENCES `Users` (`user_id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- --------------------------------------------------------
-- Struktur dari tabel `Maintenance_Tasks`
-- --------------------------------------------------------

CREATE TABLE IF NOT EXISTS `Maintenance_Tasks` (
  `task_id` bigint NOT NULL AUTO_INCREMENT,
  `asset_id` bigint NOT NULL,
  `task_name` varchar(255) NOT NULL,
  `frequency_days` int NOT NULL COMMENT 'Frekuensi dalam hari (misal: 180 untuk 6 bulan)',
  `last_completed_date` date DEFAULT NULL COMMENT 'Akan di-update oleh sistem saat log dibuat',
  `notes` text,
  PRIMARY KEY (`task_id`),
  KEY `asset_id` (`asset_id`),
  CONSTRAINT `Maintenance_Tasks_ibfk_1` FOREIGN KEY (`asset_id`) REFERENCES `Assets` (`asset_id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- --------------------------------------------------------
-- Struktur dari tabel `Maintenance_Logs`
-- --------------------------------------------------------

CREATE TABLE IF NOT EXISTS `Maintenance_Logs` (
  `log_id` bigint NOT NULL AUTO_INCREMENT,
  `task_id` bigint NOT NULL,
  `provider_id` bigint DEFAULT NULL COMMENT 'NULL jika dikerjakan sendiri (DIY)',
  `completion_date` date NOT NULL,
  `cost` decimal(12,2) DEFAULT '0.00',
  `log_notes` text,
  PRIMARY KEY (`log_id`),
  KEY `task_id` (`task_id`),
  KEY `provider_id` (`provider_id`),
  CONSTRAINT `Maintenance_Logs_ibfk_1` FOREIGN KEY (`task_id`) REFERENCES `Maintenance_Tasks` (`task_id`) ON DELETE CASCADE,
  CONSTRAINT `Maintenance_Logs_ibfk_2` FOREIGN KEY (`provider_id`) REFERENCES `Service_Providers` (`provider_id`) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

COMMIT;

/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
