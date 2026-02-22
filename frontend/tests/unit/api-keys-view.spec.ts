import { render, screen } from '@testing-library/vue';
import { vi } from 'vitest';
import APIKeysView from '@/views/APIKeysView.vue';
import { apiClient } from '@/services/api';

describe('APIKeysView', () => {
  it('renders API key management controls', async () => {
    vi.spyOn(apiClient, 'get').mockResolvedValue({
      data: { items: [] },
    });

    render(APIKeysView);

    expect(await screen.findByText('Auth Context')).toBeInTheDocument();
    expect(screen.getByText('Create API Key')).toBeInTheDocument();
    expect(screen.getByText('Existing Keys')).toBeInTheDocument();
  });
});
