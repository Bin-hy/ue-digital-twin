import axios from 'axios';

// API Base URL (Assuming backend is on port 2614)
const API_URL = 'http://localhost:2614/v1';

export interface User {
    id?: number;
    username: string;
    password?: string; // Only for creation
    created_at?: string;
    updated_at?: string;
}

export interface UserBasic {
    user_id?: number;
    nickname: string;
    s_code: string;
    gender: string;
    age: number;
    is_online?: boolean;
}

export interface UserFull extends UserBasic {
    id: number;
    username: string;
}

// User Location (existing)
export interface UserLocation {
    user_id: number;
    nickname: string;
    latitude: number;
    longitude: number;
    altitude?: number;
}

// --- Admin APIs ---

export const fetchUsers = async (page: number, pageSize: number) => {
    try {
        const response = await axios.get(`${API_URL}/users`, {
            params: { page, page_size: pageSize }
        });
        return response.data;
    } catch (error) {
        console.error("Failed to fetch users", error);
        throw error;
    }
};

export const createUser = async (data: any) => {
    try {
        const response = await axios.post(`${API_URL}/users`, data);
        return response.data;
    } catch (error) {
        console.error("Failed to create user", error);
        throw error;
    }
};

export const updateUser = async (id: number, data: any) => {
    try {
        const response = await axios.put(`${API_URL}/users/${id}`, data);
        return response.data;
    } catch (error) {
        console.error("Failed to update user", error);
        throw error;
    }
};

export const deleteUser = async (id: number) => {
    try {
        const response = await axios.delete(`${API_URL}/users/${id}`);
        return response.data;
    } catch (error) {
        console.error("Failed to delete user", error);
        throw error;
    }
};

export const updateUserStatus = async (id: number, isOnline: boolean) => {
    try {
        const response = await axios.put(`${API_URL}/users/${id}/status`, { is_online: isOnline });
        return response.data;
    } catch (error) {
        console.error("Failed to update user status", error);
        throw error;
    }
};

export const updateUserLocation = async (id: number, latitude: number, longitude: number, altitude: number = 0) => {
    try {
        const response = await axios.post(`${API_URL}/users/${id}/location`, { latitude, longitude, altitude });
        return response.data;
    } catch (error) {
        console.error("Failed to update user location", error);
        throw error;
    }
};

// --- Existing Public APIs ---

export const fetchOnlineUserLocations = async (): Promise<UserLocation[]> => {
    try {
        const response = await axios.get(`${API_URL}/users/locations`);
        if (response.data && response.data.data) {
            return response.data.data;
        }
        return [];
    } catch (error) {
        console.error("Failed to fetch locations", error);
        return [];
    }
};

export const fetchUserBasicInfo = async (userId: string | number): Promise<UserBasic | null> => {
    try {
        const response = await axios.get(`${API_URL}/users/${userId}/basic`);
        if (response.data && response.data.data) {
            return response.data.data;
        }
        return null;
    } catch (error) {
        console.error("Failed to fetch user info", error);
        return null;
    }
};
