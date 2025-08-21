<template>
  <div>
    <div class="header">
      <router-link to="/aboutproject" class="about-project">About Project</router-link>
      <h1 class="title">STACK BLOCK</h1>
      <button class="create-btn" @click="showCreate = true">+ Create New Block</button>
    </div>

    <div class="filters">
      <input
        type="text"
        v-model="searchQuery"
        placeholder="Search blocks..."
        class="search-bar"
        @input="applyFilters"
      />

      <div class="tags-filter">
        <label
          v-for="tag in tags"
          :key="tag.id"
          class="tag-checkbox"
        >
          <input
            type="checkbox"
            :value="tag.name"
            v-model="selectedTags"
            @change="applyFilters"
          />
          {{ tag.name }}
        </label>
      </div>
    </div>

    <div class="results">
      <div 
        v-for="block in blocks" 
        :key="block.id" 
        class="block-card"
      >
        <h3 class="question">{{ block.question }}</h3>
        <p class="answer">{{ block.answer }}</p>
        <div class="tags">
          <span v-for="t in block.tags" :key="t" class="tag">{{ t }}</span>
        </div>
      </div>
    </div>

    <CreateBlock 
      :visible="showCreate" 
      :apiBase="API_BASE" 
      @created="refreshData"
      @close="showCreate = false" 
    />
  </div>
</template>

<script setup>
import { ref, onMounted } from "vue"
import axios from "axios"
import CreateBlock from "./CreateBlock.vue"

const API_BASE = "http://localhost:3000"

const blocks = ref([])
const tags = ref([])
const selectedTags = ref([])
const searchQuery = ref("")
const showCreate = ref(false)

const fetchBlocks = async () => {
  const res = await axios.get(`${API_BASE}/blocks`)
  blocks.value = res.data
}

const fetchTags = async () => {
  const res = await axios.get(`${API_BASE}/tags`)
  tags.value = res.data
}

const applyFilters = async () => {
  const params = new URLSearchParams()
  if (searchQuery.value) params.append("keyword", searchQuery.value)
  if (selectedTags.value.length > 0) params.append("tags", selectedTags.value.join(","))

  const res = await axios.get(`${API_BASE}/blocks/search?${params.toString()}`)
  blocks.value = res.data
}

const refreshData = async () => {
  await fetchBlocks()
  await fetchTags()
}

onMounted(refreshData)
</script>

<style scoped>
.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}
.about-project {
  text-decoration: none;
  color: #3498db;
  font-weight: 500;
}
.about-project:hover {
  text-decoration: underline;
}
.title {
  font-size: 28px;
  font-weight: bold;
}
.create-btn {
  background: #2ecc71;
  color: white;
  border: none;
  padding: 8px 12px;
  border-radius: 6px;
  cursor: pointer;
}
.create-btn:hover {
  background: #27ae60;
}

.filters {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin: 20px 0;
}
.search-bar {
  padding: 8px 12px;
  border: 1px solid #ddd;
  border-radius: 6px;
  width: 100%;
}
.tags-filter {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
}
.tag-checkbox {
  background: #f5f5f5;
  padding: 6px 10px;
  border-radius: 8px;
  font-size: 14px;
  cursor: pointer;
}
.tag-checkbox input {
  margin-right: 6px;
}

.block-card {
  border: 1px solid #ddd;
  border-radius: 12px;
  padding: 16px;
  margin: 12px 0;
  background: #fff;
  box-shadow: 0 2px 6px rgba(0,0,0,0.05);
}
.block-card .question {
  font-weight: bold;
  margin-bottom: 8px;
}
.block-card .tags {
  margin-top: 8px;
}
.tag {
  display: inline-block;
  background: #eee;
  color: #555;
  padding: 4px 8px;
  border-radius: 6px;
  margin-right: 6px;
  font-size: 12px;
}
</style>
