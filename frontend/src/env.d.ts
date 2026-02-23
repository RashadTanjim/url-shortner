/// <reference types="vite/client" />

interface GoogleCredentialResponse {
  credential?: string;
}

interface GoogleButtonConfig {
  type?: 'standard' | 'icon';
  theme?: 'outline' | 'filled_blue' | 'filled_black';
  size?: 'large' | 'medium' | 'small';
  text?: string;
  shape?: 'pill' | 'rectangular' | 'circle' | 'square';
  width?: number;
}

interface GoogleAccountsID {
  initialize(config: {
    client_id: string;
    callback: (response: GoogleCredentialResponse) => void;
  }): void;
  renderButton(parent: HTMLElement, options: GoogleButtonConfig): void;
}

interface GoogleAccounts {
  id: GoogleAccountsID;
}

interface GoogleGlobal {
  accounts: GoogleAccounts;
}

interface Window {
  google?: GoogleGlobal;
}
