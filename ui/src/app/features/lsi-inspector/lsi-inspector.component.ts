import { ChangeDetectionStrategy } from '@angular/core';
import { Component } from '@angular/core';
import { signal } from '@angular/core';

@Component({
  selector: 'lev-lsi-inspector',
  standalone: true,
  imports: [],
  templateUrl: './lsi-inspector.component.html',
  styleUrl: './lsi-inspector.component.scss',
  changeDetection: ChangeDetectionStrategy.OnPush
})
export class LsiInspectorComponent {
  protected readonly query = signal('example');
  protected readonly score = signal(0);
}
