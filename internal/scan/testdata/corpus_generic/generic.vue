<template>
  <div>
    <h2>Vue heading</h2> <!-- want: jsx_text -->
    <button aria-label="Vue label" title='Vue title'>Click me</button> <!-- want: jsx_attribute, jsx_attribute, jsx_text -->
    <p>Mixed {{ name }} text</p> <!-- want: jsx_text, jsx_text -->
    <pre>Pre sample text</pre>
    <code>Code sample text</code>
    <img :alt="dynamicAlt" alt="Static alt" /> <!-- want: jsx_attribute -->
    <span data-title="Data attr">Span text</span> <!-- want: jsx_attribute, jsx_text -->
  </div>
</template>
<script setup lang="ts">
const title = "Vue script title" // want: js_string_assignment
const description: string = 'Vue description' // want: js_string_assignment
message.success("Vue toast") // want: js_toast_message
alert("Vue dialog") // want: js_dialog
</script>
