export default function getServerApi() {
    return 'http://localhost:3000/api'
}

export function getAuthHeaders() { 
    const userJson = sessionStorage.getItem("userLogin");
    const user = userJson ? JSON.parse(userJson) : null;
    const authToken = user ? user.token : null;
    return {
        Authorization: authToken ? `Bearer ${authToken}` : null,
    };
};