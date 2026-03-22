export function maskString(str: string | undefined | null): string {
  if (!str) return '-';
  if (str.length <= 8) return '****';
  return str.substring(0, 4) + '****' + str.substring(str.length - 4);
}

export const storage = {
  getToken: (): string | null => {
    return localStorage.getItem('token');
  },

  setToken: (token: string): void => {
    localStorage.setItem('token', token);
  },

  getUser: (): string | null => {
    return localStorage.getItem('user');
  },

  setUser: (user: string): void => {
    localStorage.setItem('user', user);
  },

  clear: (): void => {
    localStorage.removeItem('token');
    localStorage.removeItem('user');
  },
};
