import { render, screen } from '@testing-library/vue';
import APIKeysView from '@/views/APIKeysView.vue';

describe('APIKeysView', () => {
  it('renders API key management heading', () => {
    render(APIKeysView);

    expect(screen.getByText('API Keys')).toBeInTheDocument();
    expect(screen.getByText(/Enterprise API key management/i)).toBeInTheDocument();
  });
});
