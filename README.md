# ERP6 Component - PakKasir Payment Gateway

ERP6 plugin component for [PakKasir](https://pakasir.com) payment gateway integration.

## Features

- **Transaction Create** — Create payment transactions via QRIS, Virtual Account, or PayPal
- **Payment Simulation** — Simulate payments in sandbox mode for testing webhooks
- **Transaction Cancel** — Cancel pending transactions
- **Transaction Detail** — Check the status of a transaction

## Supported Payment Methods

| Method | Code |
|---|---|
| QRIS | `qris` |
| CIMB Niaga VA | `cimb_niaga_va` |
| BNI VA | `bni_va` |
| Sampoerna VA | `sampoerna_va` |
| BNC VA | `bnc_va` |
| Maybank VA | `maybank_va` |
| Permata VA | `permata_va` |
| ATM Bersama VA | `atm_bersama_va` |
| Artha Graha VA | `artha_graha_va` |
| BRI VA | `bri_va` |
| PayPal | `paypal` |

## Build

```bash
build.bat
```

## API Documentation

See: https://pakasir.com/p/docs
