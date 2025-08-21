<template>
    <div>
         <router-link to="/" class="button">home</router-link>
        <h1 class="heading">
         About The Project
        </h1>
       
    <p>
        I made this website so that i can instantly revise any important topics that i constantly forget.
    </p>
    
    </div>
</template>


<style scoped>
.heading {
  display: flex;
  align-items: center; 
  justify-content: center; 
  position: relative;
  font-family: 'Roboto', sans-serif;
  font-size: 3em;
  color: #2c3e50;
  margin: 0;
}


.button {
  position: absolute;
  left: 100;
  background: #3498db;
  color: white;
  padding: 8px 16px;
  border-radius: 6px;
  text-decoration: none;
  font-size: 1rem;
  z-index: 10; 
}

.button:hover {
  background: #2980b9;
}
</style>