<template>
  <section>
    <h2>Operations Dashboard</h2>
    <p>Integrated view for recruitment, compliance controls, case workflow, and audit traceability.</p>
    <div class="grid">
      <article class="box"><h3>Recruitment</h3><p>Bulk import, dedupe merge, smart search and matching.</p></article>
      <article class="box"><h3>Compliance</h3><p>Qualification lifecycle, expiry alerts, and medication restrictions.</p></article>
      <article class="box"><h3>Case Ledger</h3><p>Transactional case workflow with idempotency and timeline history.</p></article>
      <article class="box"><h3>Audit Backbone</h3><p>Append-only logs with before/after snapshots and exports.</p></article>
    </div>
  </section>
</template>

<style scoped>
.grid { display: grid; grid-template-columns: repeat(2, minmax(220px, 1fr)); gap: 12px; margin-top: 12px; }
.box { border: 1px solid #d1d5db; border-radius: 8px; padding: 12px; background: #fff; }
</style>
