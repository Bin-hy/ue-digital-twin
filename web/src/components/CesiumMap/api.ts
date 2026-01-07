import axios from 'axios';

// API Base URL (Assuming backend is on port 2614)
const API_URL = 'http://localhost:2614/v1';

export interface UserLocation {
    user_id: number;
    nickname: string;
    latitude: number;
    longitude: number;
}

export interface UserBasicInfo {
    user_id: number;
    nickname: string;
    s_code: string;
    gender: string;
    age: number;
}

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

export const fetchUserBasicInfo = async (userId: string | number): Promise<UserBasicInfo | null> => {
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
