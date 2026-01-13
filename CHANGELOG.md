# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.0.0] - 2024-01-13

### Added

#### Core Features
- Three-tier membership system (Basic, Pro, Enterprise)
- Permission checking service with feature-based access control
- Offline license management with HMAC-SHA256 signing
- Quota management with daily usage tracking
- Configurable tier system with custom features and limits

#### Database Support
- GORM-based models (MySQL, PostgreSQL, SQLite)
- Auto-migration support
- User membership tracking
- License activation records
- Usage statistics

#### Web Framework Integration
- Gin middleware for quota checking
- Gin middleware for feature checking
- Gin middleware for tier validation
- Easy integration with existing applications

#### Examples
- Basic usage example
- Gin framework integration example
- Complete API handler example

#### Documentation
- Comprehensive README with quick start guide
- API documentation
- Testing guide
- Integration examples

### Security
- HMAC-SHA256 license signature verification
- Anti-replay protection (one-time activation)
- Secure secret key management

## [1.0.0-rc.1] - 2024-01-12

### Added
- Initial release candidate
- Core membership functionality
- License generation and verification
