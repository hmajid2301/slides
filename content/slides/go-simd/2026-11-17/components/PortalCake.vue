<template>
  <!-- Portal nod for the emulated width: pixel cake, "the cake is a lie". -->
  <div class="cake">
    <svg viewBox="0 0 12 12" width="64" height="64" shape-rendering="crispEdges">
      <rect x="5" y="0" width="2" height="1" fill="#ffd84a" /><rect x="5" y="1" width="2" height="3" fill="#fff" />
      <rect x="1" y="4" width="10" height="2" fill="#fff" /><rect x="1" y="6" width="10" height="2" fill="#5a2a14" />
      <rect x="1" y="8" width="10" height="1" fill="#fff" /><rect x="1" y="9" width="10" height="2" fill="#5a2a14" />
      <rect x="2" y="4" width="1" height="1" fill="#e8342a" /><rect x="8" y="4" width="1" height="1" fill="#e8342a" />
      <rect x="0" y="11" width="12" height="1" fill="#04121c" />
    </svg>
    <span>the cake<br>is a lie</span>
  </div>
</template>

<style scoped>
.cake { display: flex; align-items: center; gap: 10px; }
.cake svg { filter: drop-shadow(3px 3px 0 #04121c); }
.cake span { font: 700 18px/1.3 var(--arc-pixel); letter-spacing: .08em; color: #ffd0e0; text-shadow: 2px 2px 0 #04121c; }
</style>
