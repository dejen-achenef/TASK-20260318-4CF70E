<template>
  <section>
    <h2>Matching and Recommendations</h2>
    <div class="toolbar">
      <input v-model="payload.keyword" placeholder="Keyword" />
      <input v-model="skillText" placeholder="Skills (comma separated)" />
      <input v-model="payload.education" placeholder="Education" />
      <input v-model.number="payload.experienceYears" type="number" min="0" placeholder="Experience years" />
      <label>Weights:</label>
      <input v-model.number="payload.skillsWeight" type="number" min="0" max="100" placeholder="Skills" />
      <input v-model.number="payload.experienceWeight" type="number" min="0" max="100" placeholder="Experience" />
      <input v-model.number="payload.educationWeight" type="number" min="0" max="100" placeholder="Education" />
      <button v-if="canMatchPositions" @click="runCandidateToPosition">Match Positions</button>
      <button v-if="canMatchCandidates" @click="runPositionToCandidate">Match Candidates</button>
    </div>

    <div class="panels">
      <article>
        <h3>Match Results</h3>
        <EmptyState v-if="results.length===0" text="No match results yet." />
        <table v-else class="table">
          <thead><tr><th>Name</th><th>Score</th><th>Reasons</th><th>Recommend</th></tr></thead>
          <tbody>
            <tr v-for="row in results" :key="`${mode}-${row.entity_id}`">
              <td>{{ row.name }}</td>
              <td><strong>{{ row.score }}</strong></td>
              <td>{{ (row.reasons || []).join(" | ") }}</td>
              <td>
                <button v-if="showSimilarButton" @click="loadSimilar(row.entity_id)">Similar</button>
              </td>
            </tr>
          </tbody>
        </table>
      </article>
      <article>
        <h3>Similarity Panel</h3>
        <EmptyState v-if="similar.length===0" text="Select a result to load similar entities." />
        <ul v-else>
          <li v-for="item in similar" :key="item.entity_id">{{ item.name }} - {{ item.score }} ({{ (item.reasons || []).join(", ") }})</li>
        </ul>
      </article>
    </div>
  </section>
</template>

<script setup>
import { computed, reactive, ref } from "vue";
import { matchCandidates, matchPositions, recommendCandidates, recommendPositions } from "../services/api";
import EmptyState from "../components/EmptyState.vue";
import { useUiStore } from "../stores/uiStore";
import { useAuthStore } from "../stores/authStore";

const ui = useUiStore();
const auth = useAuthStore();
const perms = computed(() => new Set(auth.user?.permissions ?? []));
const canMatchPositions = computed(() => perms.value.has("match:positions"));
const canMatchCandidates = computed(() => perms.value.has("match:candidates"));
const showSimilarButton = computed(() => {
  if (mode.value === "candidate") return perms.value.has("recommend:candidates");
  return perms.value.has("recommend:positions");
});
const mode = ref("position");
const skillText = ref("");
const results = ref([]);
const similar = ref([]);
const payload = reactive({
  keyword: "",
  education: "",
  experienceYears: 0,
  skillsWeight: 50,
  experienceWeight: 30,
  educationWeight: 20,
});

async function runCandidateToPosition() {
  mode.value = "position";
  try {
    const resp = await matchPositions({
      keyword: payload.keyword,
      skills: splitSkills(skillText.value),
      education: payload.education,
      experience_years: Number(payload.experienceYears || 0),
      weights: mappedWeights(),
      sort_by: "score",
    });
    results.value = resp.data ?? [];
    similar.value = [];
  } catch (e) {
    ui.error(e?.response?.data?.message ?? "Failed to run matching.");
  }
}

async function runPositionToCandidate() {
  mode.value = "candidate";
  try {
    const resp = await matchCandidates({
      keyword: payload.keyword,
      skills: splitSkills(skillText.value),
      education: payload.education,
      min_experience_years: Number(payload.experienceYears || 0),
      weights: mappedWeights(),
      sort_by: "score",
    });
    results.value = resp.data ?? [];
    similar.value = [];
  } catch (e) {
    ui.error(e?.response?.data?.message ?? "Failed to run matching.");
  }
}

async function loadSimilar(id) {
  try {
    const resp =
      mode.value === "candidate"
        ? await recommendCandidates(id)
        : await recommendPositions(id);
    similar.value = resp.data ?? [];
  } catch (e) {
    ui.error(e?.response?.data?.message ?? "Failed to load recommendations.");
  }
}

function mappedWeights() {
  return {
    skills_weight: Number(payload.skillsWeight || 0),
    experience_weight: Number(payload.experienceWeight || 0),
    education_weight: Number(payload.educationWeight || 0),
  };
}

function splitSkills(value) {
  return (value || "").split(",").map((s) => s.trim()).filter(Boolean);
}
</script>

<style scoped>
.toolbar { display: flex; flex-wrap: wrap; gap: 8px; margin-bottom: 12px; }
input { border: 1px solid #cbd5e1; border-radius: 6px; padding: 7px; }
button { padding: 7px 10px; border: 1px solid #cbd5e1; border-radius: 6px; background: #fff; cursor: pointer; }
.panels { display: grid; grid-template-columns: 1.5fr 1fr; gap: 12px; }
article { border: 1px solid #e5e7eb; border-radius: 8px; padding: 10px; background: #fff; }
.table { width: 100%; border-collapse: collapse; }
th, td { border: 1px solid #e5e7eb; padding: 8px; font-size: 13px; text-align: left; }
</style>
