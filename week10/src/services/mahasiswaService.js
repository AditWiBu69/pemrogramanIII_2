// src/services/mahasiswaService.js
import axios from "axios";

const BASE_URL = "http://localhost:8088/api"; // Ganti sesuai base URL server kamu

export const getAllMahasiswa = async () => {
  const response = await axios.get(`${BASE_URL}/mahasiswa`);
  return response.data.data || [];
};

export const getMahasiswaByNpm = async (npm) => {
  const response = await axios.get(`${BASE_URL}/mahasiswa/${npm}`);
  return response.data.data;
};

export const postMahasiswa = async (payload) => {
  const response = await axios.post(`${BASE_URL}/mahasiswa`, payload);
  return response.data;
};

export const updateMahasiswa = async (npm, payload) => {
  const response = await axios.put(`${BASE_URL}/mahasiswa/${npm}`, payload);
  return response.data;
};

export const deleteMahasiswa = async (npm) => {
  const response = await axios.delete(`${BASE_URL}/mahasiswa/${npm}`);
  return response.data;
};
