<template>
  <div v-if="!user" class="login-page">
    <h1>Cinema Booking Login</h1>
    <button type="button" @click="loginGoogle">Login with Google</button>
  </div>

  <div v-else class="container">
    <div class="topbar">
      <h1>Cinema Seat Booking</h1>

      <div>
        <strong>{{ user.name }}</strong>
<small>{{ user.uid }}</small>
        <span class="role">({{ role }})</span>
        <button @click="logout">Logout</button>
      </div>
    </div>

    <div v-if="role === 'USER'">
      <h2>Customer Seat Map</h2>

      <div class="grid">
        <button
          v-for="seat in seats"
          :key="seat.id"
          :class="seat.status"
          @click="lockSeat(seat)"
        >
          {{ seat.id }}
        </button>
      </div>

      <div v-if="bookingId" class="pay-box">
        <p>Booking Ready</p>
        <button @click="payBooking">Pay Now</button>
      </div>
    </div>

    <div v-if="role === 'ADMIN'">
      <h2>Admin Dashboard</h2>

      <select v-model="filterStatus" @change="loadBookings">
        <option value="">ALL</option>
        <option value="PENDING">PENDING</option>
        <option value="PAID">PAID</option>
        <option value="TIMEOUT">TIMEOUT</option>
      </select>

      <table>
        <thead>
          <tr>
            <th>ID</th>
            <th>Seat</th>
            <th>User</th>
            <th>Username</th>
            <th>Status</th>
            <th>Expires At</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="b in bookings" :key="b.id">
            <td>{{ b.id }}</td>
            <td>{{ b.seat_id }}</td>
            <td>{{ b.user_id }}</td>
            <td>{{ b.username }}</td>
            <td>{{ b.status }}</td>
            <td>{{ b.expires_at }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import axios from 'axios'
import { signInWithPopup, GoogleAuthProvider, signOut } from "firebase/auth"
import { auth } from "./lib/firebase"

const API_URL = import.meta.env.VITE_API_URL
const WS_URL = import.meta.env.VITE_WS_URL
const SHOW_ID = import.meta.env.VITE_SHOW_ID
const ADMIN_EMAIL = import.meta.env.VITE_ADMIN_EMAIL

const seats = ref([])
const bookingId = ref(null)
const user = ref(null)
const role = ref('USER')

async function loadSeats() {
  const res = await axios.get(`${API_URL}/shows/${SHOW_ID}/seats`)
  seats.value = res.data.seats
}

async function lockSeat(seat) {
  if (seat.status !== 'AVAILABLE') return

  try {
    const res = await axios.post(
      `${API_URL}/shows/${SHOW_ID}/seats/${seat.id}/lock`,
      {},
      {
        headers: {
          'X-User-ID': user.value?.uid || user.value?.email || 'anonymous',
          'X-Username': user.value?.name || 'Guest',
          'X-Role': role.value
        }
      }
    )

    bookingId.value = res.data.booking.id

    if (role.value === 'ADMIN') {
      await loadBookings()
    }
  } catch (err) {
    console.error("lock error:", err.response?.data || err)

    alert(err.response?.data?.error || err.message)
  }
}

async function payBooking() {
  await axios.post(
    `${API_URL}/bookings/${bookingId.value}/pay`
  )

  bookingId.value = null
  await loadBookings()
}

onMounted(() => {
  loadSeats()
  loadBookings()

  const ws = new WebSocket(WS_URL)

  ws.onmessage = async (event) => {
  const data = JSON.parse(event.data)

  const seat = seats.value.find(
    s => s.id === data.seat_id
  )

  if (seat) {
    seat.status = data.status
  }

  if (role.value === 'ADMIN') {
    await loadBookings()
  }
}
})
const bookings = ref([])
const filterStatus = ref('')

async function loadBookings() {
  const url = filterStatus.value
    ? `${API_URL}/admin/bookings?status=${filterStatus.value}`
    : `${API_URL}/admin/bookings`

  console.log("loading bookings with role:", role.value)

  const res = await axios.get(url, {
    headers: {
      'X-Role': role.value
    }
  })

  console.log("bookings response:", res.data)

  bookings.value = res.data.bookings || []
}

async function loginGoogle() {
  const provider = new GoogleAuthProvider()

  const result = await signInWithPopup(auth, provider)

  user.value = {
    uid: result.user.uid,
    name: result.user.displayName,
    email: result.user.email,
    photo: result.user.photoURL
  }

  role.value = result.user.email === ADMIN_EMAIL
    ? 'ADMIN'
    : 'USER'

  await loadSeats()

  if (role.value === 'ADMIN') {
    await loadBookings()
  }
}

async function logout() {
  await signOut(auth)
  user.value = null
}

</script>

<style>
body {
  margin: 0;
  font-family: Arial;
}

.container {
  padding: 30px;
}

.grid {
  display: grid;
  grid-template-columns: repeat(5, 80px);
  gap: 10px;
}

button {
  height: 60px;
  border: none;
  cursor: pointer;
  font-weight: bold;
}

.AVAILABLE {
  background: green;
  color: white;
}

.LOCKED {
  background: orange;
}

.BOOKED {
  background: red;
  color: white;
}

.pay-box {
  margin-top: 20px;
}

table {
  margin-top: 12px;
  border-collapse: collapse;
  width: 100%;
}

th,
td {
  border: 1px solid #ccc;
  padding: 8px;
  font-size: 12px;
}

.login-page {
  padding: 40px;
  text-align: center;
}

.topbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
}

.role {
  margin: 0 12px;
  color: #666;
}
</style>