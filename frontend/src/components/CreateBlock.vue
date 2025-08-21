<template>
  <div v-if="visible" class="create-block">
    <h2>Add New Block</h2>
    <input v-model="newBlock.question" placeholder="Question" />
    <textarea v-model="newBlock.answer" placeholder="Answer"></textarea>
    <input v-model="newTagInput" placeholder="Add tags (comma separated)" />

    <div class="actions">
      <button @click="createBlock">Create Block</button>
      <button class="cancel" @click="$emit('close')">Cancel</button>
    </div>
  </div>
</template>

<script setup>
import { ref } from "vue"
import axios from "axios"

const props = defineProps({
  visible: Boolean,
  apiBase: String,
})

const emit = defineEmits(["created", "close"])

const newBlock = ref({ question: "", answer: "", tags: [] })
const newTagInput = ref("")

const createBlock = async () => {
  const tags = newTagInput.value.split(",").map(t => t.trim()).filter(Boolean)
  const blockData = {
    id: crypto.randomUUID(),
    question: newBlock.value.question,
    answer: newBlock.value.answer,
    tags: tags
  }
  await axios.post(`${props.apiBase}/blocks`, blockData)
  newBlock.value = { question: "", answer: "", tags: [] }
  newTagInput.value = ""
  emit("created")   
  emit("close")     
}
</script>

<style scoped>
.create-block {
  position: fixed;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  background: white;
  border: 1px solid #ccc;
  border-radius: 12px;
  padding: 20px;
  max-width: 500px;
  width: 100%;
  z-index: 1000;
  box-shadow: 0 4px 12px rgba(0,0,0,0.1);
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.create-block input, .create-block textarea {
  padding: 8px;
  border: 1px solid #ccc;
  border-radius: 6px;
}
.actions {
  display: flex;
  justify-content: space-between;
}
.actions .cancel {
  background: #e74c3c;
}
.actions button {
  background: #2ecc71;
  color: white;
  border: none;
  padding: 10px;
  border-radius: 6px;
  cursor: pointer;
}
.actions button:hover {
  opacity: 0.9;
}
</style>
