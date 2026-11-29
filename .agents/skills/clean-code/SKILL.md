---
name: Clean Code Skill
description: Kode terstruktur rapi agar AI tidak bingung dan tidak merusak fitur lama saat fitur bertambah.
---

# Clean Code Skill

Gunakan standar ini saat menulis atau merapikan kode agar proyek tetap mudah dipahami dan dikembangkan bersama AI coding agent.

## Aturan Utama
1. **Satu Fungsi Satu Tugas:** Pecah fungsi yang terlalu panjang menjadi helper kecil yang jelas namanya.
2. **Jangan Duplikasi Logika:** Jika ada dua bagian kode yang melakukan hal serupa, ekstrak menjadi satu fungsi/komponen bersama.
3. **Early Return:** Hindari percabangan `if/else` bertingkat yang dalam; tangani kondisi gagal lebih dulu dan return lebih awal.
4. **Penamaan Jelas:** Gunakan nama variabel dan file yang langsung menjelaskan tujuannya (hindari singkatan membingungkan).
5. **Perubahan Terfokus:** Saat menambah fitur atau memperbaiki bug, ubah hanya file yang relevan dan jaga perilaku fitur lain tetap stabil.
