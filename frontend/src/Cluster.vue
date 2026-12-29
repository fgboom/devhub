<template>
  <svg class="cluster" viewBox="0 0 530 180" fill="none" aria-hidden="true">
    <defs>
      <pattern id="grid" width="88" height="44" patternUnits="userSpaceOnUse">
        <path
          d="M0 0 88 44M88 0 0 44"
          stroke="#61cfc0"
          stroke-opacity=".18"
          stroke-width=".7"
        />
      </pattern>
      <linearGradient id="top" x2=".9" y2=".9">
        <stop stop-color="#76ffcc" />
        <stop offset="1" stop-color="#14bf9f" />
      </linearGradient>
      <linearGradient id="left" x2=".95" y2=".4">
        <stop stop-color="#166e68" />
        <stop offset="1" stop-color="#159789" />
      </linearGradient>
      <linearGradient id="right" x2="1" y2=".2">
        <stop stop-color="#043533" />
        <stop offset="1" stop-color="#11605a" />
      </linearGradient>
      <radialGradient id="light">
        <stop stop-color="#0fffb5" stop-opacity=".32" />
        <stop offset="1" stop-color="#0bb" stop-opacity="0" />
      </radialGradient>
      <g id="rack" stroke="#58eac4" stroke-width=".8" stroke-linejoin="round">
        <path fill="url(#left)" d="M-57 0 0 28.5V46L-57 17.5Z" />
        <path fill="url(#right)" d="M57 0 0 28.5V46L57 17.5Z" />
        <path fill="url(#top)" d="M-57 0 0-28.5 57 0 0 28.5Z" />
        <path
          d="M9 33 14 30.5M19 28 24 25.5"
          stroke="#83ffcd"
          stroke-width="3"
        />
        <path d="M-47 14 -19 28" stroke="#082c31" stroke-width="3" />
      </g>
      <g id="node" stroke="#68dfcd" stroke-width=".9">
        <path d="M-22 0 0 11 22 0V24L0 35-22 24Z" fill="#0b4647" />
        <path d="M-22 0 0-11 22 0 0 11Z" fill="#1f8273" />
        <path d="M0 11V35" />
      </g>
    </defs>
    <rect width="530" height="180" fill="url(#grid)" />
    <ellipse cx="310" cy="90" rx="220" ry="130" fill="url(#light)" />
    <g stroke="#4ae8bc" stroke-width="1.15">
      <path
        d="M39 118 139 68 250 123 324 86 400 124 506 71M212 180 290 141M322 95 447 33 551 85M249 79 185 47 227 26"
        stroke-dasharray="4 4"
      />
      <path d="M123 161 191 127 230 147 297 114M345 120 418 156 485 123" />
      <g fill="#9bffdd">
        <circle cx="123" cy="161" r="3" />
        <circle cx="139" cy="68" r="3" />
        <circle cx="485" cy="123" r="3" />
        <circle cx="447" cy="33" r="3" />
        <circle cx="227" cy="26" r="3" />
      </g>
    </g>
    <use href="#node" x="180" y="86" />
    <use href="#node" x="433" y="83" />
    <path d="m219 113 81-41 81 41-81 41Z" fill="#103a3d" stroke="#49dec3" />
    <use href="#rack" x="300" y="94" />
    <use href="#rack" x="300" y="70" />
    <use href="#rack" x="300" y="46" />
    <path d="m270 46 30-15 30 15-30 15Z" stroke="#c6ffed" />
    <path
      d="m288 44 10-1-2 6m6 2 12-6"
      stroke="#075751"
      stroke-width="3"
      stroke-linecap="round"
    />
  </svg>
</template>
