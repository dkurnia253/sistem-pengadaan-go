---
name: Skill Responsive Desain
description: Tampilan otomatis rapi di HP, tablet, dan laptop tanpa overflow atau tombol kekecilan.
requires: Web / Frontend
---

# Skill Responsive Desain

Gunakan panduan ini setiap kali membangun atau mengubah halaman UI agar nyaman dipakai di layar HP, tablet, maupun desktop.

## Aturan Utama
1. **Mobile-First Layout:** Mulai styling dari layar kecil (`360px+`), lalu kembangkan ke `sm:`, `md:`, dan `lg:`.
2. **Tanpa Horizontal Scroll:** Pastikan tidak ada elemen yang meluber keluar layar (`overflow-x-hidden` pada wrapper jika perlu, gunakan `min-w-0` di flex/grid item, dan `break-words` untuk teks panjang).
3. **Target Sentuh Nyaman:** Tombol, link interaktif, dan input minimal berukuran `40px–44px` di perangkat sentuh agar mudah diklik jari.
4. **Grid Adaptif:** Gunakan pola responsif yang rapi (misal `grid-cols-1 sm:grid-cols-2 lg:grid-cols-3`) agar kartu tidak terjepit di layar sempit.
5. **Tipografi & Jarak Terbaca:** Jaga lebar baris teks maksimal sekitar `65ch` dan beri padding tepi (`px-4 sm:px-6`) agar konten tidak menempel ke pinggir layar HP.
